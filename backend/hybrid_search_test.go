package main

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// fakeGemini は、埋め込みの API（models/gemini-embedding-2:embedContent）の最小の偽物。返すベクトルは vector で決める。
type fakeGemini struct {
	mu     sync.Mutex
	status int // 0 以外なら、その状態を返す
	body   string
	texts  []string // 受け取った文
	bad    []string // 形の違う要求
	wait   chan struct{}
	vector func(text string) []float64
}

func (f *fakeGemini) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.texts)
}

func (f *fakeGemini) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model   string `json:"model"`
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		Dims int `json:"outputDimensionality"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	f.mu.Lock()
	if err != nil || r.Method != http.MethodPost || r.URL.Path != "/models/gemini-embedding-2:embedContent" || r.URL.RawQuery != "" ||
		r.Header.Get("x-goog-api-key") != "test-key" || req.Model != "models/gemini-embedding-2" || req.Dims != 768 || len(req.Content.Parts) != 1 {
		f.bad = append(f.bad, fmt.Sprintf("%s %s %+v %v", r.Method, r.URL, req, err))
		f.mu.Unlock()
		http.Error(w, "bad", http.StatusBadRequest)
		return
	}
	text := req.Content.Parts[0].Text
	f.texts = append(f.texts, text)
	status, body, wait := f.status, f.body, f.wait
	f.mu.Unlock()
	if wait != nil {
		<-wait
	}
	switch {
	case status != 0:
		w.WriteHeader(status)
	case body != "":
		_, _ = w.Write([]byte(body))
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{"embedding": map[string]any{"values": f.vector(text)}})
	}
}

// nearVec は、検索語のベクトル（1, 0, 0, …）との類似度が sim になる、768 次元のベクトル。
func nearVec(sim float64) []float64 {
	v := make([]float64, embedDims)
	v[0], v[1] = sim, math.Sqrt(1-sim*sim)
	return v
}

func hybridApp(t *testing.T) (*testApp, *fakeGemini) {
	t.Helper()
	fake := &fakeGemini{vector: func(string) []float64 { return nearVec(1) }}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	app := newApp(t, func(m map[string]string) { m["SEARCH_ENGINE"] = "hybrid"; m["GEMINI_API_KEY"] = " test-key\n" })
	app.srv.embed.baseURL = srv.URL
	t.Cleanup(func() {
		if len(fake.bad) > 0 {
			t.Errorf("API の呼び方が違います: %v", fake.bad)
		}
	})
	return app, fake
}

func (a *testApp) search(query string) pageBody {
	a.t.Helper()
	var p pageBody
	r := a.get("/api/recruits?per_page=50&"+query, nil)
	if r.Status != 200 {
		a.t.Fatalf("%s: %d %s", query, r.Status, r.Body)
	}
	r.JSON(a.t, &p)
	return p
}

func (a *testApp) setNear(id int32, model string, sim float64) {
	a.t.Helper()
	if err := setEmbedding(context.Background(), a.pool, id, model, nearVec(sim)); err != nil {
		a.t.Fatal(err)
	}
}

// setFar は、表示中の求人の全部に、検索語から遠い埋め込みを入れる（近さの中央値を 0.5 にする）。
func (a *testApp) setFar() {
	a.t.Helper()
	for id := int32(1); id <= 40; id++ {
		if a.queryInt("SELECT count(*) FROM recruits WHERE is_displayed AND id = $1", id) == 1 {
			a.setNear(id, embedStoredModel, 0.5)
		}
	}
}

func TestHybridSearchFindsByMeaning(t *testing.T) {
	app, fake := hybridApp(t)
	const q = "ｘｙｚｚｙ plugh"
	if n := app.queryInt("SELECT count(*) FROM recruits WHERE search_text LIKE search_pattern($1)", q); n != 0 {
		t.Fatalf("前提: 言葉では 0 件のはず: %d", n)
	}
	hidden := int32(app.queryInt("SELECT id FROM recruits WHERE NOT is_displayed LIMIT 1"))
	app.setFar()
	app.setNear(5, embedStoredModel, 0.80)
	app.setNear(3, embedStoredModel, 0.95)
	app.setNear(9, embedStoredModel, 0.5+semanticMargin-0.01) // 中央値との差が足りない
	app.setNear(7, "gemini-embedding-001/768", 0.99)          // モデルが違う
	app.setNear(hidden, embedStoredModel, 0.99)               // 非表示

	p := app.search("q=" + urlEscape(" ｘｙｚｚｙ　 plugh　"))
	if got := fmt.Sprint(idsOf(p)); got != "[3 5]" || p.Total != 2 {
		t.Fatalf("意味の近い順: %s total=%d", got, p.Total)
	}
	if fake.texts[0] != "task: search result | query: "+q {
		t.Errorf("検索語の渡し方: %q", fake.texts[0])
	}
	// 件数（facets）も同じ候補を使い、API は呼び直さない
	var f facets
	app.get("/api/facets?q="+urlEscape(q), nil).JSON(t, &f)
	if f.Total != 2 || fake.calls() != 1 {
		t.Errorf("facets: total=%d API %d 回", f.Total, fake.calls())
	}
	// 条件との AND
	area := app.queryInt("SELECT area_codes[1] FROM recruit_search WHERE id = 3")
	want := app.queryInt("SELECT count(*) FROM recruit_search WHERE id IN (3, 5) AND $1::int = ANY(area_codes)", area)
	if p := app.search(fmt.Sprintf("q=%s&area=%d", urlEscape(q), area)); p.Total != want || idsOf(p)[0] != 3 {
		t.Errorf("条件との AND: %v（期待 %d 件）", idsOf(p), want)
	}
}

func TestHybridSearchFusesKeywordAndMeaning(t *testing.T) {
	app, _ := hybridApp(t)
	pg := newApp(t) // 同じ内容の DB を、キーワードだけで
	q := "q=" + urlEscape("温室")
	keyword := idsOf(pg.search(q))
	if len(keyword) < 3 {
		t.Fatalf("前提: 「温室」は 3 件以上のはず: %v", keyword)
	}
	both, only := keyword[len(keyword)-1], int32(0)
	for id := int32(1); only == 0; id++ {
		if !slices.Contains(keyword, id) && app.queryInt("SELECT count(*) FROM recruits WHERE is_displayed AND id = $1", id) == 1 {
			only = id
		}
	}
	app.setFar()
	app.setNear(both, embedStoredModel, 0.80)
	app.setNear(only, embedStoredModel, 0.90)
	got := idsOf(app.search(q))
	if got[0] != both {
		t.Errorf("キーワードと意味の両方に当たる求人 %d が先頭のはず: %v", both, got)
	}
	if !slices.Contains(got, only) || len(got) != len(keyword)+1 {
		t.Errorf("キーワードの全件と、意味だけの求人 %d が入るはず: %v（キーワード %v）", only, got, keyword)
	}
	for _, id := range keyword {
		if !slices.Contains(got, id) {
			t.Errorf("キーワードに当たる求人 %d が落ちました", id)
		}
	}
	// 語のワイルドカードは、ただの文字
	if p := app.search("q=" + urlEscape("%%")); p.Total != 0 {
		t.Errorf("%%%% は 0 件のはず: %d", p.Total)
	}
}

// bm25Order は、言葉の順位を SQL とは別に計算したもの（表示中の求人の id。得点が 0 の求人は入らない）。
func bm25Order(t *testing.T, app *testApp, terms ...string) []int32 {
	t.Helper()
	ctx := t.Context()
	fold := func(sql string, args ...any) (out string) {
		if err := app.pool.QueryRow(ctx, sql, args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	grams := map[string]bool{}
	for _, term := range terms {
		rs := []rune(fold("SELECT search_fold($1)", term))
		if len(rs) == 1 {
			grams[string(rs)] = true
		}
		for i := 0; i+1 < len(rs); i++ {
			grams[string(rs[i:i+2])] = true
		}
	}
	docs, total := map[int32]string{}, 0
	for id := int32(1); id <= 40; id++ {
		if app.queryInt("SELECT count(*) FROM recruits WHERE is_displayed AND id = $1", id) == 1 {
			docs[id] = fold("SELECT search_text || ' ' || search_fold(category) FROM recruits WHERE id = $1", id)
			total += utf8.RuneCountInString(docs[id])
		}
	}
	n, avg := float64(len(docs)), float64(total)/float64(len(docs))
	score := map[int32]float64{}
	for g := range grams {
		df := 0.0
		for _, d := range docs {
			if strings.Contains(d, g) {
				df++
			}
		}
		for id, d := range docs {
			if tf := float64(strings.Count(d, g)); tf > 0 {
				score[id] += math.Log(1+(n-df+0.5)/(df+0.5)) * tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(utf8.RuneCountInString(d))/avg))
			}
		}
	}
	ids := slices.Sorted(maps.Keys(score))
	slices.SortStableFunc(ids, func(a, b int32) int {
		if math.Abs(score[a]-score[b]) < 1e-9 {
			return 0
		}
		return cmp.Compare(score[b], score[a])
	})
	return ids
}

func TestHybridSearchRanksWordsByBM25(t *testing.T) {
	app, _ := hybridApp(t)
	pg := newApp(t)
	for _, terms := range [][]string{{"温室"}, {"植物", "夜"}, {"来園者", "仕事"}, {"がいど"}} {
		q := "q=" + urlEscape(strings.Join(terms, " "))
		hits := idsOf(pg.search(q))
		want := []int32{}
		for _, id := range bm25Order(t, app, terms...) {
			if slices.Contains(hits, id) { // 一部だけ合う求人は、候補に入らない
				want = append(want, id)
			}
		}
		if got := idsOf(app.search(q)); len(hits) == 0 || len(want) != len(hits) || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%v: %v（期待 %v。LIKE %v）", terms, got, want, hits)
		}
	}
	// すべての語が入っている求人は、一部の文字だけが合う、意味の近い求人がたくさんあっても、先頭の近くに残る
	hit := idsOf(pg.search("q=" + urlEscape("菌類 仕事")))
	if len(hit) != 1 {
		t.Fatalf("前提: 「菌類 仕事」は 1 件のはず: %v", hit)
	}
	app.setFar()
	near := slices.DeleteFunc(idsOf(pg.search("q=")), func(id int32) bool { return id == hit[0] })
	for i, id := range near[:12] {
		app.setNear(id, embedStoredModel, 0.70+float64(i)/1000)
	}
	if got := idsOf(app.search("q=" + urlEscape("菌類 仕事"))); got[0] != hit[0] || len(got) != semanticLimit+1 {
		t.Errorf("すべての語が入っている求人 %d が先頭のはず: %v", hit[0], got)
	}
	app.setFar()
	// 文で探したとき: 言葉がよく合うほうが、意味の近さで少し負けていても上に来る
	const q = "お客さんに花を教える仕事"
	order := bm25Order(t, app, q)
	first, third := order[0], order[2]
	app.setNear(first, embedStoredModel, 0.70)
	app.setNear(third, embedStoredModel, 0.72)
	if got := idsOf(app.search("q=" + urlEscape(q))); fmt.Sprint(got) != fmt.Sprint([]int32{first, third}) {
		t.Errorf("文での検索: %v（期待 [%d %d]）", got, first, third)
	}
}

func TestHybridSearchFallsBackToKeyword(t *testing.T) {
	app, fake := hybridApp(t)
	pg := newApp(t)
	want := fmt.Sprint(idsOf(pg.search("q=" + urlEscape("温室"))))
	app.setFar()
	app.setNear(3, embedStoredModel, 0.9)
	ready := func() { app.srv.embed.mu.Lock(); app.srv.embed.downUntil = time.Time{}; app.srv.embed.mu.Unlock() }
	for name, set := range map[string]func(){
		"429":      func() { fake.status = 429 },
		"壊れた JSON": func() { fake.body = "{" },
		"次元が違う":    func() { fake.body = `{"embedding":{"values":[1,2]}}` },
		"0 だけ": func() {
			fake.body = `{"embedding":{"values":[` + strings.TrimSuffix(strings.Repeat("0,", embedDims), ",") + `]}}`
		},
	} {
		ready()
		fake.mu.Lock()
		fake.status, fake.body = 0, ""
		set()
		fake.mu.Unlock()
		n := fake.calls()
		for range 2 { // 2 回目は、聞かずにキーワードで探す
			if got := fmt.Sprint(idsOf(app.search("q=" + urlEscape("温室")))); got != want {
				t.Errorf("%s: %s（期待 %s）", name, got, want)
			}
		}
		if fake.calls() != n+1 {
			t.Errorf("%s: 作れなかったあとは、しばらく聞かないはず: %d 回", name, fake.calls()-n)
		}
	}
	// 失敗は覚えない: 明ければ、また聞いて、意味でも探す
	fake.mu.Lock()
	fake.status, fake.body = 0, ""
	fake.mu.Unlock()
	ready()
	if got := idsOf(app.search("q=" + urlEscape("温室"))); !slices.Contains(got, 3) {
		t.Errorf("明けたあとは、意味でも探すはず: %v", got)
	}
	// 検索語が無い・1 文字・記号だけのときは、API を呼ばない
	n := fake.calls()
	for _, q := range []string{"", "q=", "q=" + urlEscape("室"), "q=" + urlEscape("！？")} {
		app.search(q)
	}
	if fake.calls() != n {
		t.Errorf("意味で探せない語で API を呼びました: %d 回", fake.calls()-n)
	}
}

func TestEmbedderSharesOneCall(t *testing.T) {
	fake := &fakeGemini{vector: func(string) []float64 { return nearVec(1) }, wait: make(chan struct{})}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	e := newEmbedder("test-key")
	e.baseURL = srv.URL
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for i := range errs {
		c := context.Background()
		if i == 0 {
			c = ctx
		}
		wg.Go(func() { _, errs[i] = e.query(c, "同じ語") })
		for i == 0 && fake.calls() == 0 { // 1 本目が API に届いてから、残りを始める
			time.Sleep(time.Millisecond)
		}
	}
	cancel() // 1 本目の人が接続を切っても、残りは結果を受け取る
	close(fake.wait)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("%d 本目: %v", i, err)
		}
	}
	if fake.calls() != 1 {
		t.Errorf("同じ語の API の呼び出し: %d 回", fake.calls())
	}
	for i := range embedCacheSize + 10 {
		if _, err := e.query(context.Background(), fmt.Sprintf("語 %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if len(e.cache) != embedCacheSize || len(e.order) != embedCacheSize {
		t.Errorf("覚えておく語の数: %d %d", len(e.cache), len(e.order))
	}
}

func TestEmbedRecruits(t *testing.T) {
	app, fake := hybridApp(t)
	ctx := t.Context()
	shown := int(app.queryInt("SELECT count(*) FROM recruits WHERE is_displayed"))
	targets, err := embedTargets(ctx, app.pool, false)
	if err != nil || len(targets) != shown {
		t.Fatalf("対象: %d %v（表示中 %d）", len(targets), err, shown)
	}
	// 途中で失敗したら止まり、次は続きから
	fake.vector = func(string) []float64 {
		if len(fake.texts) > 2 {
			return nil
		}
		return nearVec(0.9)
	}
	if n, err := embedRecruits(ctx, app.pool, app.srv.embed, targets); n != 2 || err == nil {
		t.Fatalf("途中の失敗: %d %v", n, err)
	}
	var title, corporate string
	if err := app.pool.QueryRow(ctx, "SELECT category, corporate FROM recruits WHERE id = $1", targets[0].id).Scan(&title, &corporate); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(fake.texts[0], "title: "+title+" | text: "+corporate) {
		t.Errorf("求人の渡し方: %q", fake.texts[0])
	}
	fake.vector = func(string) []float64 { return nearVec(0.9) }
	rest, _ := embedTargets(ctx, app.pool, false)
	if n, err := embedRecruits(ctx, app.pool, app.srv.embed, rest); err != nil || n != shown-2 {
		t.Fatalf("続き: %d %v", n, err)
	}
	if n := app.queryInt("SELECT count(*) FROM recruit_embeddings WHERE model = $1", embedStoredModel); int(n) != shown {
		t.Errorf("入った件数: %d", n)
	}
	if again, _ := embedTargets(ctx, app.pool, false); len(again) != 0 {
		t.Errorf("2 回目の対象: %d", len(again))
	}
	if all, _ := embedTargets(ctx, app.pool, true); len(all) != shown {
		t.Errorf("--all の対象: %d", len(all))
	}
	// CLI: 対象が無ければ API を呼ばない。--dry-run はキーが無くても動く
	n := fake.calls()
	for _, c := range []struct {
		args []string
		env  map[string]string
		code int
		out  string
	}{
		{nil, map[string]string{"DATABASE_URL": app.url}, 1, "GEMINI_API_KEY が未設定"},
		{nil, map[string]string{"GEMINI_API_KEY": "k"}, 1, "DATABASE_URL が未設定"},
		{nil, map[string]string{"DATABASE_URL": app.url, "GEMINI_API_KEY": "k"}, 0, "0 / 0 件"},
		{[]string{"--dry-run", "--all"}, map[string]string{"DATABASE_URL": app.url}, 0, fmt.Sprintf("対象: %d 件", shown)},
	} {
		var code int
		out := captureStdout(t, func() { code = embedRecruitsMain(c.args, testEnvMap(c.env)) })
		if code != c.code || !strings.Contains(out, c.out) {
			t.Errorf("%v: %d %q", c.args, code, out)
		}
	}
	if fake.calls() != n {
		t.Error("CLI が API を呼びました")
	}
}
