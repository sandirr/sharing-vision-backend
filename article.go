package main

import (
	"database/sql"
	"errors"
)

var errNotFound = errors.New("article tidak ditemukan")

// Article adalah isi yang dikirim pemakai API. Tag binding berisi aturan validasi dari soal.
type Article struct {
	Title    string `json:"title" binding:"required,min=20,max=200"`
	Content  string `json:"content" binding:"required,min=200"`
	Category string `json:"category" binding:"required,min=3,max=100"`
	Status   string `json:"status" binding:"required,oneof=publish draft thrash"`
}

// SavedArticle adalah article yang sudah tersimpan, jadi sudah punya id.
type SavedArticle struct {
	ID int64 `json:"id"`
	Article
}

// articleStore berisi semua query ke tabel posts.
type articleStore struct {
	db *sql.DB
}

func (s articleStore) create(a Article) error {
	_, err := s.db.Exec(
		"INSERT INTO posts (title, content, category, status) VALUES (?, ?, ?, ?)",
		a.Title, a.Content, a.Category, a.Status,
	)
	return err
}

// list mengembalikan satu halaman article, terbaru lebih dulu, dan jumlah seluruhnya.
// Status kosong berarti semua status.
func (s articleStore) list(status string, limit, offset uint64) ([]SavedArticle, int, error) {
	var total int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM posts WHERE ? = '' OR status = ?", status, status,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(
		`SELECT id, title, content, category, status FROM posts
		WHERE ? = '' OR status = ?
		ORDER BY id DESC LIMIT ? OFFSET ?`,
		status, status, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	articles := []SavedArticle{} // bukan nil, supaya JSON-nya [] dan bukan null
	for rows.Next() {
		var a SavedArticle
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status); err != nil {
			return nil, 0, err
		}
		articles = append(articles, a)
	}
	return articles, total, rows.Err()
}

func (s articleStore) get(id uint64) (SavedArticle, error) {
	var a SavedArticle
	err := s.db.QueryRow(
		"SELECT id, title, content, category, status FROM posts WHERE id = ?", id,
	).Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errNotFound
	}
	return a, err
}

func (s articleStore) update(id uint64, a Article) error {
	return expectOneRow(s.db.Exec(
		"UPDATE posts SET title = ?, content = ?, category = ?, status = ? WHERE id = ?",
		a.Title, a.Content, a.Category, a.Status, id,
	))
}

func (s articleStore) delete(id uint64) error {
	return expectOneRow(s.db.Exec("DELETE FROM posts WHERE id = ?", id))
}

func expectOneRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return errNotFound
	}
	return err
}
