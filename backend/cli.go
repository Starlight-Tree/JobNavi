package main

// 道具（CLI）の入口（サブコマンドの振り分け）と、道具が共通で使う部品（引数の読み取り・DB と保存先の用意・DB の失敗の文）。
// サブコマンドごとの処理は、migrate.go・seed.go・imagescli.go・search_index.go・hybrid_search.go（embed-recruits）・main.go（healthcheck）。

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// runCLI は道具（マイグレーション・ダミーデータ・運営用の画像の操作・索引づくり）。引数が無い・serve のときは API を起動する。
func runCLI(args []string) int {
	switch args[0] {
	case "migrate":
		return migrateMain(args[1:], os.LookupEnv)
	case "seed":
		return seedMain(args[1:], os.LookupEnv)
	case "seed-images":
		return seedImagesMain(args[1:], os.LookupEnv)
	case "images":
		return imagesMain(args[1:], os.LookupEnv)
	case "search-index":
		return searchIndexMain(args[1:], os.LookupEnv)
	case "embed-recruits":
		return embedRecruitsMain(args[1:], os.LookupEnv)
	case "healthcheck":
		return healthcheckMain(os.LookupEnv)
	}
	fmt.Println("usage: api [serve | migrate | seed | seed-images | images | search-index | embed-recruits | healthcheck] …")
	return 2
}

func flagValue(args []string, name string) (string, bool) {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

// newToolServer は、道具（CLI）が使う、HTTP を持たない server（DB・保存先・ログだけ）。
func newToolServer(e env) (*server, func(), error) {
	cfg, err := loadConfig(e)
	if err != nil {
		return nil, nil, fmt.Errorf("設定エラー: %w", err)
	}
	ctx := context.Background()
	pool, err := openPool(ctx, cfg.DatabaseURL, 2)
	if err != nil {
		return nil, nil, errors.New("DB に接続できません")
	}
	st, err := newStorage(cfg)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("設定エラー: %w", err)
	}
	return &server{cfg: cfg, db: pool, store: st, logf: func(string, ...any) {}}, pool.Close, nil
}

// openToolPool は、道具が使う DB の接続プール。作れなければ、固定の文を出して ok=false（呼び出し側は終了コード 1 で終わる）。
func openToolPool(ctx context.Context, url string) (pool *pgxpool.Pool, ok bool) {
	pool, err := openPool(ctx, url, 2)
	if err != nil {
		fmt.Println("失敗しました。DB への接続か SQL の実行でエラーです")
		return nil, false
	}
	return pool, true
}

// printDBFailure は、DB の失敗の文を出す。接続情報を含みうる例外の本文は出さず、種類だけ出す。
func printDBFailure(err error) {
	fmt.Printf("失敗しました（%T）。DB への接続か SQL の実行でエラーです\n", err)
}
