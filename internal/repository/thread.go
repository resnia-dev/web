package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Reply struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	ParentID  string    `json:"parent_id,omitempty"`
	Upvotes   int       `json:"upvotes"`
	Approved  bool      `json:"approved"`
}

type Thread struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Upvotes   int       `json:"upvotes"`
	Pinned    bool      `json:"pinned"`
	Locked    bool      `json:"locked"`
	Approved  bool      `json:"approved"`
	Replies   []Reply   `json:"replies"`
}

type ThreadStore struct {
	dir string
	mu  sync.RWMutex
}

func NewThreadStore(dir string) (*ThreadStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create thread dir: %w", err)
	}
	return &ThreadStore{dir: dir}, nil
}

func (s *ThreadStore) path() string {
	return filepath.Join(s.dir, "threads.json")
}

func (s *ThreadStore) load() ([]Thread, error) {
	data, err := os.ReadFile(s.path())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var threads []Thread
	if err := json.Unmarshal(data, &threads); err != nil {
		return nil, err
	}
	return threads, nil
}

func (s *ThreadStore) save(threads []Thread) error {
	out, err := json.MarshalIndent(threads, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(), out, 0644)
}

func (s *ThreadStore) List() ([]Thread, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	threads, err := s.load()
	if err != nil {
		return nil, err
	}

	var approved []Thread
	for _, t := range threads {
		if t.Approved {
			approved = append(approved, t)
		}
	}
	sort.Slice(approved, func(i, j int) bool {
		if approved[i].Pinned != approved[j].Pinned {
			return approved[i].Pinned
		}
		return approved[i].CreatedAt.After(approved[j].CreatedAt)
	})
	return approved, nil
}

func (s *ThreadStore) ListAll() ([]Thread, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.load()
}

func (s *ThreadStore) Get(slug string) (*Thread, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	threads, err := s.load()
	if err != nil {
		return nil, err
	}
	for _, t := range threads {
		if t.Slug == slug && t.Approved {
			return &t, nil
		}
	}
	return nil, nil
}

func (s *ThreadStore) Add(t Thread) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		threads = nil
	}
	threads = append(threads, t)
	return s.save(threads)
}

func (s *ThreadStore) AddReply(slug string, r Reply) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	for i := range threads {
		if threads[i].Slug == slug {
			threads[i].Replies = append(threads[i].Replies, r)
			return s.save(threads)
		}
	}
	return fmt.Errorf("thread not found: %s", slug)
}

func (s *ThreadStore) Vote(slug string, delta int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	for i := range threads {
		if threads[i].Slug == slug {
			threads[i].Upvotes += delta
			return s.save(threads)
		}
	}
	return fmt.Errorf("thread not found: %s", slug)
}

func (s *ThreadStore) VoteReply(slug, replyID string, delta int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	for i := range threads {
		if threads[i].Slug == slug {
			for j := range threads[i].Replies {
				if threads[i].Replies[j].ID == replyID {
					threads[i].Replies[j].Upvotes += delta
					return s.save(threads)
				}
			}
			return fmt.Errorf("reply not found: %s", replyID)
		}
	}
	return fmt.Errorf("thread not found: %s", slug)
}

func (s *ThreadStore) Approve(slug string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	for i := range threads {
		if threads[i].Slug == slug {
			threads[i].Approved = true
			return s.save(threads)
		}
	}
	return fmt.Errorf("thread not found: %s", slug)
}

func (s *ThreadStore) ApproveReply(slug, replyID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	for i := range threads {
		if threads[i].Slug == slug {
			for j := range threads[i].Replies {
				if threads[i].Replies[j].ID == replyID {
					threads[i].Replies[j].Approved = true
					return s.save(threads)
				}
			}
			return fmt.Errorf("reply not found: %s", replyID)
		}
	}
	return fmt.Errorf("thread not found: %s", slug)
}

func (s *ThreadStore) Delete(slug string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	threads, err := s.load()
	if err != nil {
		return err
	}
	var filtered []Thread
	for _, t := range threads {
		if t.Slug != slug {
			filtered = append(filtered, t)
		}
	}
	return s.save(filtered)
}

func Slugify(title string) string {
	s := strings.ToLower(title)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' {
			return r
		}
		return -1
	}, s)
	parts := strings.Fields(s)
	if len(parts) > 8 {
		parts = parts[:8]
	}
	return strings.Join(parts, "-")
}
