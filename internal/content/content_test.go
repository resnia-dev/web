package content

import (
	"testing"
	"testing/fstest"
)

func TestLoadParsesFrontmatter(t *testing.T) {
	fs := fstest.MapFS{
		"blog/hello.md": &fstest.MapFile{Data: []byte("---\ntitle: Hello World\ndate: 2026-01-15\ndescription: A test post\ntags: go, test\n---\n\nBody here.\n")},
	}

	posts, err := Load(fs, "blog")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}

	p := posts[0]
	if p.Slug != "hello" {
		t.Errorf("slug = %q, want hello", p.Slug)
	}
	if p.Title != "Hello World" {
		t.Errorf("title = %q, want Hello World", p.Title)
	}
	if p.Description != "A test post" {
		t.Errorf("description = %q, want A test post", p.Description)
	}
	if len(p.Tags) != 2 || p.Tags[0] != "go" || p.Tags[1] != "test" {
		t.Errorf("tags = %v, want [go test]", p.Tags)
	}
	if p.HTML == "" {
		t.Error("HTML is empty")
	}
}

func TestLoadExcludesFuturePosts(t *testing.T) {
	fs := fstest.MapFS{
		"blog/future.md": &fstest.MapFile{Data: []byte("---\ntitle: Future\ndate: 2099-01-01\n---\n\nNot yet.\n")},
		"blog/past.md":   &fstest.MapFile{Data: []byte("---\ntitle: Past\ndate: 2020-01-01\n---\n\nOld.\n")},
	}

	posts, err := Load(fs, "blog")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1 (future excluded)", len(posts))
	}
	if posts[0].Title != "Past" {
		t.Errorf("title = %q, want Past", posts[0].Title)
	}
}

func TestLoadSortsNewestFirst(t *testing.T) {
	fs := fstest.MapFS{
		"blog/old.md": &fstest.MapFile{Data: []byte("---\ntitle: Old\ndate: 2020-01-01\n---\n\nOld.\n")},
		"blog/new.md": &fstest.MapFile{Data: []byte("---\ntitle: New\ndate: 2026-06-01\n---\n\nNew.\n")},
	}

	posts, _ := Load(fs, "blog")
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}
	if posts[0].Title != "New" {
		t.Errorf("first post = %q, want New", posts[0].Title)
	}
}

func TestBySlug(t *testing.T) {
	posts := []Post{
		{Slug: "hello", Title: "Hello"},
		{Slug: "world", Title: "World"},
	}

	if p := BySlug(posts, "world"); p == nil || p.Title != "World" {
		t.Errorf("BySlug(world) = %v, want World", p)
	}
	if p := BySlug(posts, "missing"); p != nil {
		t.Errorf("BySlug(missing) = %v, want nil", p)
	}
}
