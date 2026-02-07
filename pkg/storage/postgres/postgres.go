package postgres

import (
	"GoNews/pkg/storage"
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(connStr string) (*Storage, error) {
	db, err := pgxpool.Connect(context.Background(), connStr)
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

func (s *Storage) Posts() ([]storage.Post, error) {
	rows, err := s.db.Query(context.Background(), "SELECT id, author, title, content, created_at FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []storage.Post
	for rows.Next() {
		var p storage.Post
		// Эти поля (ID, Author...) Go берет из пакета storage!
		err = rows.Scan(&p.ID, &p.Author, &p.Title, &p.Content, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (s *Storage) AddPost(p storage.Post) error {
	_, err := s.db.Exec(context.Background(),
		"INSERT INTO posts (author, title, content, created_at) VALUES ($1, $2, $3, $4)",
		p.Author, p.Title, p.Content, p.CreatedAt)
	return err
}

func (s *Storage) UpdatePost(p storage.Post) error {
	_, err := s.db.Exec(context.Background(),
		"UPDATE posts SET author=$1, title=$2, content=$3 WHERE id=$4",
		p.Author, p.Title, p.Content, p.ID)
	return err
}

func (s *Storage) DeletePost(p storage.Post) error {
	_, err := s.db.Exec(context.Background(), "DELETE FROM posts WHERE id=$1", p.ID)
	return err
}
