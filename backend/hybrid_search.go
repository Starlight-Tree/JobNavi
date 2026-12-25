package main

// ハイブリッド検索（SEARCH_ENGINE=hybrid）。言葉の順位（BM25）と、意味の近さ（埋め込みのコサイン類似度）の順位を、Postgres の中で 1 つの並びに合わせる。
// 検索のサーバーは増やさない。求人の埋め込みは recruit_embeddings（0006）にあり、検索のときに作るのは、検索語の埋め込み 1 本だけ（Gemini API）。
// ここが決めるのは候補の id と並びだけ。表示中か・条件・権限は、いつも SQL が判定する（recruits.go）。
// 検索語の埋め込みを作れないときは errEmbedUnavailable。呼び出し側は、キーワードだけの検索（LIKE）に戻る。エラーの文は固定（キー・本文を含めない）。
//
//	api embed-recruits             表示中の求人のうち、埋め込みが無いものだけを作る（1 件につき API を 1 回呼ぶ）
//	api embed-recruits --all       すべて作り直す（求人の文章を変えたあと）
//	api embed-recruits --dry-run   API を呼ばずに、対象の件数だけを出す

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
)

const (
	embedModel       = "gemini-embedding-2"
	embedDims        = 768
	embedStoredModel = embedModel + "/768" // recruit_embeddings.model。求人の側と検索語の側で、モデルか次元が違うものは比べない
	embedBaseURL     = "https://generativelanguage.googleapis.com/v1beta"
	embedTimeout     = 4 * time.Second
	embedCooldown    = 10 * time.Second // 作れなかったあと、この間は聞かずにキーワードだけで探す
	embedMaxParallel = 4                // 同時に待つ数の上限。超えた分は待たずにキーワードだけで探す
	embedMaxBody     = 1 << 20
	embedCacheSize   = 500 // 覚えておく検索語の数。一覧と件数（facets）が同じ語で続けて来るので、API を呼ぶのは 1 回で済む

	rrfK          = 60 // 順位の合わせ方（Reciprocal Rank Fusion）の定数。一般的な既定値
	semanticLimit = 10 // 意味の近さで足す求人の数の上限
	// 検索語との類似度が、全求人の中央値よりこれ以上高い求人だけを足す。検索語によって類似度の水準が違い（関係のない語でも 0.6 前後になる）、固定の値では分けられない。
	// 2026-12-26 に、本物のモデルと seed の求人 26 件・検索語 14 個で決めた。最も近い求人と中央値の差は、合う求人がある 8 語のうち 7 語で 0.042 以上、無い 6 語で 0.036 以下（docs/development.md）。
	semanticMargin = 0.04
)

var errEmbedUnavailable = errors.New("埋め込みを作れません")

// embedder は、文を埋め込み（数の並び）にする。検索語の分は、直近の embedCacheSize 語を覚えておく。
type embedder struct {
	key     string
	baseURL string // テストで差し替える
	client  *http.Client
	slots   chan struct{}

	mu        sync.Mutex
	downUntil time.Time
	cache     map[string]*embedEntry
	order     []string // 古い順
}

// embedEntry は検索語 1 つの結果。done が閉じるまでは作っている途中（同じ語の要求は、これを待つ）。
type embedEntry struct {
	done   chan struct{}
	vector []float64
	err    error
}

func newEmbedder(key string) *embedder {
	return &embedder{
		key: key, baseURL: embedBaseURL,
		client: &http.Client{
			Timeout: embedTimeout,
			// 3xx は辿らない（API キーを別のホストへ送らないため）
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		slots: make(chan struct{}, embedMaxParallel),
		cache: map[string]*embedEntry{},
	}
}

// embedQueryText・embedDocumentText は、検索語と求人の、モデルに渡す形。gemini-embedding-2 は、用途を task_type ではなく、この前置きで受け取る。
func embedQueryText(q string) string { return "task: search result | query: " + q }

func embedDocumentText(title, body string) string {
	if title == "" {
		title = "none"
	}
	return "title: " + title + " | text: " + body
}

// call は、文 1 つの埋め込みを作る（API を 1 回呼ぶ）。
func (e *embedder) call(ctx context.Context, text string) ([]float64, error) {
	body, err := json.Marshal(map[string]any{
		"model":                "models/" + embedModel,
		"content":              map[string]any{"parts": []any{map[string]any{"text": text}}},
		"outputDimensionality": embedDims,
	})
	if err != nil {
		return nil, errEmbedUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/models/"+embedModel+":embedContent", bytes.NewReader(body))
	if err != nil {
		return nil, errEmbedUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", e.key)
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w（届きません）", errEmbedUnavailable)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, embedMaxBody))
	if err != nil {
		return nil, fmt.Errorf("%w（届きません）", errEmbedUnavailable)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w（API が %d を返しました）", errEmbedUnavailable, resp.StatusCode)
	}
	var out struct {
		Embedding struct {
			Values []float64 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Embedding.Values) != embedDims {
		return nil, fmt.Errorf("%w（応答を読めません）", errEmbedUnavailable)
	}
	norm := 0.0
	for _, x := range out.Embedding.Values {
		norm += x * x
	}
	if norm == 0 || math.IsInf(norm, 0) {
		return nil, fmt.Errorf("%w（応答を読めません）", errEmbedUnavailable)
	}
	return out.Embedding.Values, nil
}

// query は検索語の埋め込み。同じ語は覚えておいたものを返し、作っている途中なら、それを待つ。失敗は覚えない。
func (e *embedder) query(ctx context.Context, q string) ([]float64, error) {
	e.mu.Lock()
	if hit, ok := e.cache[q]; ok {
		e.mu.Unlock()
		select {
		case <-hit.done:
			return hit.vector, hit.err
		case <-ctx.Done():
			return nil, errEmbedUnavailable
		}
	}
	if time.Now().Before(e.downUntil) {
		e.mu.Unlock()
		return nil, fmt.Errorf("%w（一時的に使っていません）", errEmbedUnavailable)
	}
	select {
	case e.slots <- struct{}{}:
	default:
		e.mu.Unlock()
		return nil, fmt.Errorf("%w（混み合っています）", errEmbedUnavailable)
	}
	entry := &embedEntry{done: make(chan struct{})}
	if len(e.order) >= embedCacheSize {
		delete(e.cache, e.order[0])
		e.order = e.order[1:]
	}
	e.cache[q] = entry
	e.order = append(e.order, q)
	e.mu.Unlock()

	// 検索した人が接続を切っても、待っているほかの要求のために最後まで作る（長さは client の Timeout が決める）
	vector, err := e.call(context.WithoutCancel(ctx), embedQueryText(q))
	<-e.slots
	e.mu.Lock()
	entry.vector, entry.err = vector, err
	if err != nil {
		e.downUntil = time.Now().Add(embedCooldown)
		if e.cache[q] == entry {
			delete(e.cache, q)
			for i, k := range e.order {
				if k == q {
					e.order = append(e.order[:i], e.order[i+1:]...)
					break
				}
			}
		}
	}
	e.mu.Unlock()
	close(entry.done)
	return vector, err
}

// meaningful は、意味で探せる検索語か（文字か数字が 2 つ以上）。1 文字と記号だけの語は、キーワードだけで探す。
func meaningful(q string) bool {
	n := 0
	for _, r := range q {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			n++
		}
	}
	return n >= 2
}

// hybridSQL は、2 つの順位を合わせて、候補の id を並べる。
//
//	候補: キーワードがすべて入っている求人（recruits.go の LIKE と同じ条件。doc.hit）の全部と、意味の近い求人（sem）
//	kw:   言葉の順位（BM25。k1 = 1.2、b = 0.75）。珍しい言葉を重く見て、長い文の有利と、同じ言葉の繰り返しを抑える。
//	      日本語は単語の間に空白が無いので、2 文字ずつに区切って数える（1 文字の語は、その 1 文字）。職種名は 2 回分に数える。
//	      すべて入っている求人が 1 件でもあれば、順位を付けるのはその求人だけ。1 件も無いとき（文で探したときなど）は、一部の文字だけが合う求人にも付け、
//	      意味の近い求人の並びに使う（一部が合うだけでは、候補に入らない）
//	sem:  検索語と意味が近い求人の順位。類似度が、全求人の中央値より $4 以上高いものを、近い順に $5 件まで
//
// 合わせ方は RRF: それぞれの 1/(rrfK+順位) を足す。同点は、キーワードに当たったもの → id の順。
// 拡張（pgvector・pg_textsearch）は足さず、SQL で全件を計算する。求人が数千件を超えたら、索引のある拡張に替える。
const hybridSQL = `
WITH pat AS (SELECT array_agg(search_pattern(t)) AS p FROM unnest($1::text[]) AS t),
gram AS (
  SELECT DISTINCT substr(f, i, 2) AS g
  FROM (SELECT search_fold(t) AS f FROM unnest($1::text[]) AS t) AS x, generate_series(1, greatest(length(f) - 1, 1)) AS i WHERE f <> ''
),
doc AS (
  SELECT id, body, hit, hit OR NOT bool_or(hit) OVER () AS ranked, length(body) / avg(length(body)) OVER () AS len, count(*) OVER () AS n
  FROM (
    SELECT s.id, s.search_text || ' ' || COALESCE(search_fold(s.category), '') AS body, s.search_text LIKE ALL (pat.p) AS hit
    FROM recruits s, pat WHERE s.is_displayed
  ) AS d
),
tf AS (
  SELECT id, ranked, n, len, tf, count(*) OVER (PARTITION BY g) AS df
  FROM (SELECT doc.id, doc.ranked, doc.n, doc.len, gram.g, (length(body) - length(replace(body, g, ''))) / length(g) AS tf FROM doc, gram) AS c WHERE tf > 0
),
kw AS (
  SELECT id, row_number() OVER (ORDER BY sum(ln(1 + (n - df + 0.5) / (df + 0.5)) * tf * (1.2 + 1) / (tf + 1.2 * (1 - 0.75 + 0.75 * len))) DESC, id) AS r
  FROM tf WHERE ranked GROUP BY id
),
near AS (
  SELECT e.recruit_id AS id,
    (SELECT sum(a * b) / NULLIF(sqrt(sum(a * a)) * sqrt(sum(b * b)), 0) FROM unnest(e.vector, $2::float8[]) AS u(a, b)) AS sim
  FROM recruit_embeddings e JOIN recruits s ON s.id = e.recruit_id
  WHERE s.is_displayed AND e.model = $3 AND cardinality(e.vector) = cardinality($2::float8[])
),
sem AS (
  SELECT id, row_number() OVER (ORDER BY sim DESC, id) AS r FROM near
  WHERE sim >= (SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY sim) FROM near) + $4::float8 ORDER BY sim DESC, id LIMIT $5::int
)
SELECT doc.id::bigint FROM doc LEFT JOIN kw USING (id) LEFT JOIN sem USING (id)
WHERE doc.hit OR sem.r IS NOT NULL
ORDER BY COALESCE(1.0 / ($6::int + kw.r), 0) + COALESCE(1.0 / ($6::int + sem.r), 0) DESC, doc.hit DESC, doc.id`

// hybridIDs は、ハイブリッド検索の候補の id（並びの順）。語が無い・意味で探せない語・埋め込みを作れないときは (nil, false) で、キーワードだけの検索に戻る。
// API の返事を待つ間は、DB の接続を持たない。
func (s *server) hybridIDs(ctx context.Context, q string) ([]int64, bool, error) {
	terms := keywordTerms(q)
	text := strings.Join(strings.FieldsFunc(q, isPySpace), " ")
	if len(terms) == 0 || !meaningful(text) {
		return nil, false, nil
	}
	vector, err := s.embed.query(ctx, text)
	if err != nil {
		s.logf("意味の検索を使えないので、キーワードだけで探しました: %v", err) // 本文は固定の文（キー・検索語を含まない）
		return nil, false, nil
	}
	rows, err := s.db.Query(ctx, hybridSQL, terms, vector, embedStoredModel, semanticMargin, semanticLimit, rrfK)
	if err != nil {
		return nil, false, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, false, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, true, nil
}

// ---- 求人の埋め込みづくり（api embed-recruits）----

type embedTarget struct {
	id          int32
	title, body string
}

// embedTargets は、埋め込みを作る求人。all でなければ、いまのモデルの埋め込みが無いものだけ。文は、キーワード検索の対象の列（engineSearchable）から作る。
func embedTargets(ctx context.Context, db querier, all bool) ([]embedTarget, error) {
	rows, err := db.Query(ctx,
		"SELECT r.id, COALESCE(r.category, ''), concat_ws(E'\\n', "+strings.Join(engineSearchable[1:], ", ")+") FROM recruits r "+ // 列名は固定の文字列だけ
			"WHERE r.is_displayed AND ($1::bool OR NOT EXISTS (SELECT 1 FROM recruit_embeddings e WHERE e.recruit_id = r.id AND e.model = $2)) ORDER BY r.id",
		all, embedStoredModel)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (embedTarget, error) {
		var t embedTarget
		return t, r.Scan(&t.id, &t.title, &t.body)
	})
}

// embedRecruits は、対象の求人の埋め込みを 1 件ずつ作って入れる。途中で失敗したら、そこで止める（入れた分は残る。次は続きから。--all は、初めから）。
func embedRecruits(ctx context.Context, db interface {
	querier
	execer
}, e *embedder, targets []embedTarget) (int, error) {
	for i, t := range targets {
		vector, err := e.call(ctx, embedDocumentText(t.title, t.body))
		if err != nil {
			return i, err
		}
		if err := setEmbedding(ctx, db, t.id, embedStoredModel, vector); err != nil {
			return i, err
		}
	}
	return len(targets), nil
}

func embedRecruitsMain(args []string, e env) int {
	key, url := strings.TrimSpace(e.str("GEMINI_API_KEY")), e.str("DATABASE_URL")
	dryRun := hasFlag(args, "--dry-run")
	if url == "" {
		fmt.Println("失敗しました。DATABASE_URL が未設定です")
		return 1
	}
	if key == "" && !dryRun {
		fmt.Println("失敗しました。GEMINI_API_KEY が未設定です")
		return 1
	}
	ctx := context.Background()
	pool, err := openPool(ctx, url, 2)
	if err != nil {
		fmt.Println("失敗しました。DB への接続か SQL の実行でエラーです")
		return 1
	}
	defer pool.Close()
	targets, err := embedTargets(ctx, pool, hasFlag(args, "--all"))
	if err != nil {
		fmt.Printf("失敗しました（%T）。DB への接続か SQL の実行でエラーです\n", err)
		return 1
	}
	if dryRun {
		fmt.Printf("対象: %d 件（API は呼んでいません）\n", len(targets))
		return 0
	}
	n, err := embedRecruits(ctx, pool, newEmbedder(key), targets)
	fmt.Printf("%d / %d 件の埋め込みを入れました\n", n, len(targets))
	switch {
	case errors.Is(err, errEmbedUnavailable):
		fmt.Printf("失敗しました。%s\n", err)
		return 1
	case err != nil:
		fmt.Printf("失敗しました（%T）。DB への接続か SQL の実行でエラーです\n", err)
		return 1
	}
	return 0
}
