package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Subscriber struct {
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	Confirmed bool      `json:"confirmed"`
}

type SubscriberStore struct {
	path string
	mu   sync.Mutex
}

func NewSubscriberStore(dir string) (*SubscriberStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create subscriber dir: %w", err)
	}
	return &SubscriberStore{path: filepath.Join(dir, "subscribers.json")}, nil
}

func (s *SubscriberStore) load() ([]Subscriber, error) {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var subs []Subscriber
	if err := json.Unmarshal(data, &subs); err != nil {
		return nil, err
	}
	return subs, nil
}

func (s *SubscriberStore) save(subs []Subscriber) error {
	out, err := json.MarshalIndent(subs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, out, 0644)
}

func (s *SubscriberStore) Add(email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	subs, _ := s.load()
	for _, sub := range subs {
		if sub.Email == email {
			return nil
		}
	}
	subs = append(subs, Subscriber{
		Email:     email,
		CreatedAt: time.Now().UTC(),
		Confirmed: false,
	})
	return s.save(subs)
}

func (s *SubscriberStore) List() ([]Subscriber, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *SubscriberStore) Remove(email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	subs, err := s.load()
	if err != nil {
		return err
	}
	var filtered []Subscriber
	for _, sub := range subs {
		if sub.Email != email {
			filtered = append(filtered, sub)
		}
	}
	return s.save(filtered)
}
