package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testBodyLimit = 64 << 10 // JSON の本文の上限（仕様の値）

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
		{"閉じない配列（本文の上限まで）", strings.Repeat("[", testBodyLimit), http.StatusBadRequest, tooDeep},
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

// いちばん大きい正しい本文は、園のログイン（メール 254 文字・パスワード 128 文字の絵文字。全部エスケープで書いて約 3 KB）。上限の中に収まり、通る。
func TestJSONBodyLimitAcceptsTheLargestValidBody(t *testing.T) {
	app := newApp(t)
	email := strings.Repeat("a", 64) + "@" + strings.Repeat(strings.Repeat("b", 61)+".", 3) + "com"
	if len(email) != 254 {
		t.Fatalf("メールの長さ: %d", len(email))
	}
	app.exec("UPDATE garden_accounts SET email = $1, password_hash = $2 WHERE email = $3", email, hashPassword(strings.Repeat("😀", 128)), gardenEmail)
	var escaped strings.Builder
	for _, c := range email {
		fmt.Fprintf(&escaped, `\u%04x`, c)
	}
	body := `{"email":"` + escaped.String() + `","password":"` + strings.Repeat(`\ud83d\ude00`, 128) + `"}`
	if r := app.do(http.MethodPost, "/api/garden/auth/login", jsonHeaders(nil), []byte(body)); r.Status != 200 {
		t.Errorf("%d バイトの正しい本文: %d %s", len(body), r.Status, r.Body)
	}
}

// 上限を超えた JSON の本文は、認証の前でも後でも、どの経路でも同じ 413。上限ちょうどは、今までどおり検査へ進む。
func TestJSONBodyOverLimitIs413(t *testing.T) {
	app := newApp(t)
	app.addAuthUser("user_abcdefgh1")
	user, garden := bearerHeader(app.jwt.token(t, nil)), loginOK(t, app, gardenEmail)
	sized := func(n int) []byte { return []byte(`{"x":"` + strings.Repeat("a", n-8) + `"}`) }
	for _, c := range []struct {
		method, path string
		auth         map[string]string
		atLimit      int
	}{
		{http.MethodPost, "/api/garden/auth/login", nil, 422},
		{http.MethodPatch, "/api/auth/me", nil, 401},
		{http.MethodPatch, "/api/auth/me", user, 422},
		{http.MethodPut, "/api/garden/recruits/1/images/order", nil, 401},
		{http.MethodPut, "/api/garden/recruits/1/images/order", garden, 422},
		{http.MethodPut, "/api/garden/recruits/1/images/hero", nil, 401},
		{http.MethodPut, "/api/garden/recruits/1/images/hero", garden, 422},
	} {
		name := fmt.Sprintf("%s %s（認証 %t）", c.method, c.path, c.auth != nil)
		if r := app.do(c.method, c.path, jsonHeaders(c.auth), sized(testBodyLimit+1)); r.Status != 413 || r.Body != `{"detail":"送る内容が大きすぎます"}` {
			t.Errorf("%s 上限 + 1 バイト: %d %s", name, r.Status, truncate(r.Body, 120))
		}
		if r := app.do(c.method, c.path, jsonHeaders(c.auth), sized(testBodyLimit)); r.Status != c.atLimit {
			t.Errorf("%s 上限ちょうど: %d（期待 %d）%s", name, r.Status, c.atLimit, truncate(r.Body, 120))
		}
	}
}

// 画像の登録の本文は、JSON の上限に当たらない（別の上限 IMAGE_MAX_UPLOAD_BYTES で読む）。
func TestJSONBodyLimitDoesNotApplyToImages(t *testing.T) {
	app := newApp(t)
	garden := loginOK(t, app, gardenEmail)
	png := encodePNG(t, noise(300, 300))
	if len(png) <= testBodyLimit || !bytes.HasPrefix(png, []byte("\x89PNG")) {
		t.Fatalf("JSON の上限より大きい画像で確かめるはず: %d バイト", len(png))
	}
	rid := app.queryInt("SELECT r.id FROM recruits r JOIN garden_accounts g ON g.id = r.garden_account_id WHERE g.email = $1 ORDER BY r.id LIMIT 1", gardenEmail)
	for _, path := range []string{"/api/garden/recruits/" + itoa(rid) + "/images?alt=x", "/api/garden/profile-images?role=logo&alt=x"} {
		if r := app.upload(path, garden, "image/png", png); r.Status != 201 {
			t.Errorf("%s: %d %s", path, r.Status, r.Body)
		}
	}
}
