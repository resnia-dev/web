package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/resnia-dev/web/internal/config"
	"github.com/resnia-dev/web/internal/content"
	"github.com/resnia-dev/web/internal/handler"
	"github.com/resnia-dev/web/internal/middleware"
	"github.com/resnia-dev/web/internal/repository"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed content/blog/*.md
var blogFS embed.FS

//go:embed content/changelog/*.md
var changelogFS embed.FS

//go:embed content/docs/*.md
var docsFS embed.FS

//go:embed static/favicon.svg
var faviconSVG []byte

var funcMap = template.FuncMap{
	"safeHTML": func(s string) template.HTML { return template.HTML(s) },
}

func pageTmpl(files ...string) *template.Template {
	return template.Must(template.New("").Funcs(funcMap).ParseFS(templateFS, files...))
}

func main() {
	cfg := config.Load()

	blogPosts, err := content.Load(blogFS, "content/blog")
	if err != nil {
		log.Fatalf("load blog: %v", err)
	}

	changelogPosts, err := content.Load(changelogFS, "content/changelog")
	if err != nil {
		log.Fatalf("load changelog: %v", err)
	}

	docsPosts, err := content.Load(docsFS, "content/docs")
	if err != nil {
		log.Fatalf("load docs: %v", err)
	}

	base := "templates/base.html"
	errPage := handler.NewErrorPage(pageTmpl(base, "templates/error.html"), cfg.BaseDomain)

	modules := map[string]*template.Template{
		"conversations": pageTmpl("templates/demo-conversations.html"),
		"calendar":      pageTmpl("templates/demo-calendar.html"),
		"automations":   pageTmpl("templates/demo-automations.html"),
		"invoicing":     pageTmpl("templates/demo-invoicing.html"),
		"crm":           pageTmpl("templates/demo-crm.html"),
		"tickets":       pageTmpl("templates/demo-tickets.html"),
		"analytics":     pageTmpl("templates/demo-analytics.html"),
		"phone":         pageTmpl("templates/demo-phone.html"),
	}

	pages := handler.NewPages(
		pageTmpl("templates/landing.html"),
		pageTmpl(base, "templates/privacy.html"),
		pageTmpl(base, "templates/terms.html"),
		pageTmpl(base, "templates/support.html"),
		modules,
		errPage,
		cfg.BaseDomain,
	)
	blog := handler.NewBlog(
		pageTmpl(base, "templates/blog-index.html"),
		pageTmpl(base, "templates/blog-post.html"),
		blogPosts,
		errPage,
		cfg.BaseDomain,
	)
	changelog := handler.NewChangelog(
		pageTmpl(base, "templates/changelog.html"),
		changelogPosts,
		cfg.BaseDomain,
	)
	docs := handler.NewDocs(
		pageTmpl(base, "templates/docs-index.html"),
		pageTmpl(base, "templates/docs-page.html"),
		docsPosts,
		errPage,
		cfg.BaseDomain,
	)
	seo := handler.NewSEO(blogPosts, docsPosts, cfg.BaseDomain)
	feed := handler.NewFeed(blogPosts, cfg.BaseDomain)

	commentStore, err := repository.NewCommentStore(filepath.Join(cfg.DataDir, "comments"))
	if err != nil {
		log.Fatalf("comment store: %v", err)
	}
	comments := handler.NewComments(commentStore)

	subscriberStore, err := repository.NewSubscriberStore(filepath.Join(cfg.DataDir, "newsletter"))
	if err != nil {
		log.Fatalf("subscriber store: %v", err)
	}
	subscribe := handler.NewSubscribe(subscriberStore)

	threadStore, err := repository.NewThreadStore(filepath.Join(cfg.DataDir, "forum"))
	if err != nil {
		log.Fatalf("thread store: %v", err)
	}
	forum := handler.NewForum(
		pageTmpl(base, "templates/forum-index.html"),
		pageTmpl(base, "templates/forum-thread.html"),
		threadStore,
		errPage,
		cfg.BaseDomain,
	)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok","service":"web"}`)
	})

	mux.HandleFunc("/", pages.Landing)
	mux.HandleFunc("/privacy", pages.Privacy)
	mux.HandleFunc("/terms", pages.Terms)
	mux.HandleFunc("/support", pages.Support)
	mux.HandleFunc("/conversations", pages.Module)
	mux.HandleFunc("/calendar", pages.Module)
	mux.HandleFunc("/automations", pages.Module)
	mux.HandleFunc("/invoicing", pages.Module)
	mux.HandleFunc("/crm", pages.Module)
	mux.HandleFunc("/tickets", pages.Module)
	mux.HandleFunc("/analytics", pages.Module)
	mux.HandleFunc("/phone", pages.Module)

	mux.HandleFunc("/blog", blog.Index)
	mux.HandleFunc("/blog/", blog.Post)

	mux.HandleFunc("/changelog", changelog.Index)

	mux.HandleFunc("/docs", docs.Index)
	mux.HandleFunc("/docs/", docs.Page)

	mux.HandleFunc("/forum", forum.Index)
	mux.HandleFunc("/forum/", forum.Thread)

	mux.HandleFunc("/api/forum/threads", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			forum.CreateThread(w, r)
			return
		}
		handler.JSONMethodNotAllowed(w)
	})
	mux.HandleFunc("/api/forum/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			handler.JSONMethodNotAllowed(w)
			return
		}
		path := r.URL.Path
		switch {
		case strings.HasSuffix(path, "/replies"):
			forum.CreateReply(w, r)
		case strings.HasSuffix(path, "/vote"):
			forum.VoteThread(w, r)
		default:
			handler.JSONNotFound(w)
		}
	})

	mux.HandleFunc("/api/comments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			comments.List(w, r)
		case http.MethodPost:
			comments.Create(w, r)
		default:
			handler.JSONMethodNotAllowed(w)
		}
	})

	mux.HandleFunc("/api/subscribe", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			subscribe.Create(w, r)
		case http.MethodDelete:
			subscribe.Unsubscribe(w, r)
		default:
			handler.JSONMethodNotAllowed(w)
		}
	})

	mux.HandleFunc("/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(faviconSVG)
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(faviconSVG)
	})

	mux.HandleFunc("/feed.xml", feed.RSS)
	mux.HandleFunc("/robots.txt", seo.Robots)
	mux.HandleFunc("/sitemap.xml", seo.Sitemap)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.BindHost, cfg.Port),
		Handler:      middleware.Security(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("web listening on :%d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("web stopped")
}
