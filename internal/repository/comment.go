package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Comment struct {
	ID        string    `json:"id"`
	PostSlug  string    `json:"post_slug"`
	Author    string    `json:"author"`
	Email     string    `json:"email"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Approved  bool      `json:"approved"`
	ParentID  string    `json:"parent_id,omitempty"`
}

type CommentStore struct {
	dir string
	mu  sync.RWMutex
}

func NewCommentStore(dir string) (*CommentStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create comment dir: %w", err)
	}
	return &CommentStore{dir: dir}, nil
}

func (s *CommentStore) path(slug string) string {
	return filepath.Join(s.dir, slug+".json")
}

func (s *CommentStore) List(slug string) ([]Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.path(slug))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var comments []Comment
	if err := json.Unmarshal(data, &comments); err != nil {
		return nil, err
	}

	var approved []Comment
	for _, c := range comments {
		if c.Approved {
			approved = append(approved, c)
		}
	}
	sort.Slice(approved, func(i, j int) bool {
		return approved[i].CreatedAt.Before(approved[j].CreatedAt)
	})
	return approved, nil
}

func (s *CommentStore) ListAll(slug string) ([]Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.path(slug))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var comments []Comment
	if err := json.Unmarshal(data, &comments); err != nil {
		return nil, err
	}
	sort.Slice(comments, func(i, j int) bool {
		return comments[i].CreatedAt.Before(comments[j].CreatedAt)
	})
	return comments, nil
}

func (s *CommentStore) Add(c Comment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var comments []Comment
	data, err := os.ReadFile(s.path(c.PostSlug))
	if err == nil {
		json.Unmarshal(data, &comments)
	}

	comments = append(comments, c)
	out, err := json.MarshalIndent(comments, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(c.PostSlug), out, 0644)
}

func (s *CommentStore) Approve(slug, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path(slug))
	if err != nil {
		return err
	}
	var comments []Comment
	if err := json.Unmarshal(data, &comments); err != nil {
		return err
	}
	for i := range comments {
		if comments[i].ID == id {
			comments[i].Approved = true
			break
		}
	}
	out, _ := json.MarshalIndent(comments, "", "  ")
	return os.WriteFile(s.path(slug), out, 0644)
}

func (s *CommentStore) Delete(slug, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path(slug))
	if err != nil {
		return err
	}
	var comments []Comment
	if err := json.Unmarshal(data, &comments); err != nil {
		return err
	}
	var filtered []Comment
	for _, c := range comments {
		if c.ID != id {
			filtered = append(filtered, c)
		}
	}
	out, _ := json.MarshalIndent(filtered, "", "  ")
	return os.WriteFile(s.path(slug), out, 0644)
}
