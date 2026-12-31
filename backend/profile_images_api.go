package main

// 園が自分の法人の画像（ロゴ・バナー）を扱う API。backend/app/images_api.py の移植。
// 求人の画像（images_api.go）と同じ画像の基盤（本文の読み取り・登録・応答の形）を使う。権限の決まりも images_api.go の冒頭と同じ。

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5"
)

const maxProfileImages = 5

var rolePattern = regexp.MustCompile(`^(logo|banner)$`)

func tooManyProfileImages() *httpError {
	return newHTTPError(http.StatusConflict, fmt.Sprintf("登録できる画像は、種類ごとに %d 枚までです", maxProfileImages))
}

func (s *server) listProfileImages(w http.ResponseWriter, r *http.Request) *httpError {
	ctx, cancel := dbContext(r)
	defer cancel()
	g, e := s.currentGarden(ctx, r)
	if e != nil {
		return e
	}
	rows, err := s.db.Query(ctx,
		"SELECT "+imageBodyCols+", gi.position, gi.role FROM garden_images gi "+
			"JOIN images i ON i.id = gi.image_id WHERE gi.garden_account_id = $1 AND i.status <> 'deleted' ORDER BY gi.role, gi.position", g.ID)
	if err != nil {
		return s.dbFailure(err)
	}
	defer rows.Close()
	out := []imageBody{}
	for rows.Next() {
		b, err := s.scanImageBody(rows, false, true)
		if err != nil {
			return s.dbFailure(err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return s.dbFailure(err)
	}
	writeJSON(w, http.StatusOK, out, nil)
	return nil
}

func (s *server) uploadProfileImage(w http.ResponseWriter, r *http.Request) *httpError {
	ctx, cancel := dbContext(r)
	defer cancel()
	g, e := s.currentGarden(ctx, r)
	if e != nil {
		return e
	}
	var v validation
	alt, _ := requiredQuery(&v, r, "alt")
	role, hasRole := requiredQuery(&v, r, "role")
	if hasRole && !rolePattern.MatchString(role) {
		v.issues = append(v.issues, issue{Type: "string_pattern_mismatch", Loc: []any{"query", "role"}, Msg: "String should match pattern '^(logo|banner)$'", Input: role, Ctx: map[string]any{"pattern": "^(logo|banner)$"}})
	}
	if e := v.err(); e != nil {
		return e
	}
	p, text, e := s.readUpload(ctx, r, alt)
	if e != nil {
		return e
	}
	// 枚数の確認（法人の行をロックして数える）。画像の登録は、この確認のトランザクションを閉じてから行う
	// （images の行は garden_accounts を参照するので、ロックを持ったまま登録すると、登録が待たされて止まる）
	var count int64
	if e := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM garden_accounts WHERE id = $1 FOR UPDATE", g.ID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT count(*) FROM garden_images WHERE garden_account_id = $1 AND role = $2", g.ID, role).Scan(&count)
	}); e != nil {
		return s.dbFailure(e)
	}
	if count >= maxProfileImages {
		return tooManyProfileImages()
	}
	imageID, e := s.register(ctx, g, p, text)
	if e != nil {
		return e
	}
	// 登録している間に、同時の登録で上限に届くことがある。ロックを取り直して、もう一度数えてから結ぶ
	var unusedKey *string
	if e := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM garden_accounts WHERE id = $1 FOR UPDATE", g.ID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM garden_images WHERE garden_account_id = $1 AND role = $2", g.ID, role).Scan(&count); err != nil {
			return err
		}
		if count >= maxProfileImages {
			var err error
			unusedKey, err = unlinkIfUnused(ctx, tx, imageID) // 補償: 結べなかった画像を、その場で消す
			return err
		}
		_, err := tx.Exec(ctx,
			"INSERT INTO garden_images (garden_account_id, image_id, role, position) SELECT $1::int, $2::uuid, $3, COALESCE(MAX(position) + 1, 0) FROM garden_images "+
				"WHERE garden_account_id = $1::int AND role = $3", g.ID, imageID, role)
		return err
	}); e != nil {
		return s.dbFailure(e)
	}
	if count >= maxProfileImages {
		s.deleteObject(ctx, unusedKey)
		return tooManyProfileImages()
	}
	b, err := s.scanImageBody(s.db.QueryRow(ctx,
		"SELECT "+imageBodyCols+", gi.position, gi.role FROM garden_images gi "+
			"JOIN images i ON i.id = gi.image_id WHERE gi.image_id = $1::uuid", imageID), false, true)
	if err != nil {
		return s.dbFailure(err)
	}
	writeJSON(w, http.StatusCreated, b, nil)
	return nil
}

func (s *server) removeProfileImage(w http.ResponseWriter, r *http.Request) *httpError {
	ctx, cancel := dbContext(r)
	defer cancel()
	g, e := s.currentGarden(ctx, r)
	if e != nil {
		return e
	}
	var v validation
	imageID, _ := v.pathUUID("image_id", r.PathValue("image_id"))
	if e := v.err(); e != nil {
		return e
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return s.dbFailure(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	gone, err := tx.Exec(ctx, "DELETE FROM garden_images WHERE garden_account_id = $1 AND image_id = $2::uuid", g.ID, imageID)
	if err != nil {
		return s.dbFailure(err)
	}
	if gone.RowsAffected() == 0 {
		return newHTTPError(http.StatusNotFound, detailNoImage)
	}
	key, err := unlinkIfUnused(ctx, tx, imageID)
	if err != nil {
		return s.dbFailure(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return s.dbFailure(err)
	}
	s.deleteObject(ctx, key)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
