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
	"syscall"
	"time"

	"github.com/resnia-dev/web/internal/config"
	"github.com/resnia-dev/web/internal/content"
	"github.com/resnia-dev/web/internal/handler"
	"github.com/resnia-dev/web/internal/middleware"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed content/blog/*.md
var blogFS embed.FS

//go:embed content/changelog/*.md
var changelogFS embed.FS

func main() {
	cfg := config.Load()

	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	}).ParseFS(templateFS, "templates/*.html"))

	blogPosts, err := content.Load(blogFS, "content/blog")
	if err != nil {
		log.Fatalf("load blog: %v", err)
	}

	changelogPosts, err := content.Load(changelogFS, "content/changelog")
	if err != nil {
		log.Fatalf("load changelog: %v", err)
	}

	pages := handler.NewPages(tmpl, cfg.BaseDomain)
	blog := handler.NewBlog(tmpl, blogPosts, cfg.BaseDomain)
	seo := handler.NewSEO(blogPosts, cfg.BaseDomain)

	changelog := handler.NewChangelog(tmpl, changelogPosts, cfg.BaseDomain)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok","service":"web"}`)
	})

	mux.HandleFunc("/", pages.Landing)
	mux.HandleFunc("/privacy", pages.Privacy)
	mux.HandleFunc("/terms", pages.Terms)

	mux.HandleFunc("/blog", blog.Index)
	mux.HandleFunc("/blog/", blog.Post)

	mux.HandleFunc("/changelog", changelog.Index)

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
