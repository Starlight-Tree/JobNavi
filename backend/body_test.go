package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 入れ子が深すぎる本文は、旧 Python（RecursionError → 400）と同じ固定のエラーにする。上限が無いと、走査の再帰でスタックがあふれ、
// プロセスごと落ちる（panic ではないので、recover では救えない）。上限までの本文の結果は、上限の有無で変わらない。
func TestReadJSONBodyLimitsNesting(t *testing.T) {
	const tooDeep = "There was an error parsing the body"
	nested := func(open, close string, n int) string {
		return strings.Repeat(open, n) + "1" + strings.Repeat(close, n)
	}
	for _, c := range []struct {
		name, body string
		status     int
		detail     string
	}{
		{"上限ちょうどの配列", nested("[", "]", 10000), 0, ""},
		{"上限ちょうどのオブジェクト", nested(`{"a":`, "}", 10000), 0, ""},
		{"並んだ配列は、深さに数えない", "[" + strings.Repeat("[],", 20000) + "[]]", 0, ""},
		{"上限までの構文の誤り", strings.Repeat("[", 10000), http.StatusUnprocessableEntity, "Unprocessable Entity"},
		{"上限を超えた配列", nested("[", "]", 10001), http.StatusBadRequest, tooDeep},
		{"上限を超えたオブジェクト", nested(`{"a":`, "}", 10001), http.StatusBadRequest, tooDeep},
		{"閉じない配列 100 万段", strings.Repeat("[", 1_000_000), http.StatusBadRequest, tooDeep},
		{"閉じないオブジェクト 100 万段", strings.Repeat(`{"a":`, 1_000_000), http.StatusBadRequest, tooDeep},
	} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		_, e := readJSONBody(req)
		status, detail := 0, ""
		if e != nil {
			status, detail = e.status, e.detail
		}
		if status != c.status || detail != c.detail {
			t.Errorf("%s: %d %q（期待 %d %q）", c.name, status, detail, c.status, c.detail)
		}
	}
}
