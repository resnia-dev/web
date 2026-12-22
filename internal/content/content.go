package content

import (
	"bytes"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark"
)

// Post represents a parsed blog, changelog, or docs entry.
type Post struct {
	Slug        string
	Title       string
	Date        time.Time
	Description string
	Tags        []string
	Order       int
	HTML        string
}

// Load reads all .md files from an embed.FS directory, parses frontmatter
// and converts markdown to HTML. Results are sorted newest-first.
// Future-dated posts are included; use Published() to filter at request time.
func Load(fsys fs.FS, dir string) ([]Post, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	md := goldmark.New()
	var posts []Post

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}

		data, err := fs.ReadFile(fsys, dir+"/"+e.Name())
		if err != nil {
			continue
		}

		post := parse(data, md)
		post.Slug = strings.TrimSuffix(e.Name(), ".md")
		posts = append(posts, post)
	}

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Date.After(posts[j].Date)
	})

	return posts, nil
}

// Published returns only posts whose date is not in the future.
func Published(posts []Post) []Post {
	now := time.Now()
	var out []Post
	for _, p := range posts {
		if !p.Date.After(now) {
			out = append(out, p)
		}
	}
	return out
}

// parse splits frontmatter from markdown body and renders HTML.
// Frontmatter is delimited by --- lines with key: value pairs.
func parse(data []byte, md goldmark.Markdown) Post {
	var p Post
	body := data

	if bytes.HasPrefix(data, []byte("---\n")) || bytes.HasPrefix(data, []byte("---\r\n")) {
		rest := data[4:]
		if idx := bytes.Index(rest, []byte("\n---")); idx >= 0 {
			frontmatter := rest[:idx]
			body = rest[idx+4:]
			if len(body) > 0 && body[0] == '\n' {
				body = body[1:]
			}
			p = parseFrontmatter(frontmatter)
		}
	}

	var buf bytes.Buffer
	md.Convert(body, &buf)
	p.HTML = buf.String()

	return p
}

// parseFrontmatter extracts key: value pairs from the frontmatter block.
func parseFrontmatter(data []byte) Post {
	var p Post
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])

		switch key {
		case "title":
			p.Title = val
		case "date":
			if t, err := time.Parse("2006-01-02", val); err == nil {
				p.Date = t
			}
		case "description":
			p.Description = val
		case "tags":
			for _, tag := range strings.Split(val, ",") {
				if tag = strings.TrimSpace(tag); tag != "" {
					p.Tags = append(p.Tags, tag)
				}
			}
		case "order":
			if n, err := strconv.Atoi(val); err == nil {
				p.Order = n
			}
		}
	}
	return p
}

// ByOrder sorts posts by their Order field (ascending). Posts with order 0
// are placed after all ordered posts.
func ByOrder(posts []Post) []Post {
	out := make([]Post, len(posts))
	copy(out, posts)
	sort.SliceStable(out, func(i, j int) bool {
		oi, oj := out[i].Order, out[j].Order
		if oi == 0 {
			return false
		}
		if oj == 0 {
			return true
		}
		return oi < oj
	})
	return out
}

// BySlug returns the post with the given slug, or nil if not found.
func BySlug(posts []Post, slug string) *Post {
	for i := range posts {
		if posts[i].Slug == slug {
			return &posts[i]
		}
	}
	return nil
}
