package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// 終了の合図のあと、処理中の要求が終わるまで serve は戻らない（main が先に終わると、要求が空の応答で切れる）。
func TestServeWaitsForRequestsInProgress(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = w.Write([]byte("done"))
	})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, ln) }()

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		got <- result{string(body), err}
	}()
	<-started
	stop()
	select {
	case err := <-served:
		t.Errorf("処理中の要求を待たずに戻りました: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if r := <-got; r.err != nil || r.body != "done" {
		t.Errorf("処理中の要求の応答: %q %v", r.body, r.err)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Errorf("正常な終了なのにエラー: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("要求が終わったのに、戻りません")
	}
}
