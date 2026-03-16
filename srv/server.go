package srv

import (
	"bytes"
	"database/sql"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"srv.exe.dev/db"
	"srv.exe.dev/db/dbgen"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type Server struct {
	DB           *sql.DB
	Hostname     string
	TemplatesDir string
	StaticDir    string
	md           goldmark.Markdown
}

type indexData struct {
	Posts []dbgen.ListPublishedPostsRow
}

type postData struct {
	Title       string
	Slug        string
	Summary     string
	PublishedAt *time.Time
	ContentHTML template.HTML
}

func New(dbPath, hostname string) (*Server, error) {
	_, thisFile, _, _ := runtime.Caller(0)
	baseDir := filepath.Dir(thisFile)
	srv := &Server{
		Hostname:     hostname,
		TemplatesDir: filepath.Join(baseDir, "templates"),
		StaticDir:    filepath.Join(baseDir, "static"),
	}

	srv.md = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithStyle("monokai"),
				highlighting.WithFormatOptions(
					chromahtml.WithClasses(true),
				),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
		),
	)

	if err := srv.setUpDatabase(dbPath); err != nil {
		return nil, err
	}
	return srv, nil
}

func (s *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	q := dbgen.New(s.DB)
	posts, err := q.ListPublishedPosts(r.Context())
	if err != nil {
		slog.Error("list posts", "error", err)
		http.Error(w, "internal error", 500)
		return
	}
	data := indexData{Posts: posts}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.renderTemplate(w, "index.html", data); err != nil {
		slog.Warn("render template", "error", err)
	}
}

func (s *Server) HandlePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		http.NotFound(w, r)
		return
	}

	q := dbgen.New(s.DB)
	post, err := q.GetPostBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Render markdown to HTML
	var buf bytes.Buffer
	if err := s.md.Convert([]byte(post.Content), &buf); err != nil {
		slog.Error("render markdown", "error", err)
		http.Error(w, "internal error", 500)
		return
	}

	data := postData{
		Title:       post.Title,
		Slug:        post.Slug,
		Summary:     post.Summary,
		PublishedAt: post.PublishedAt,
		ContentHTML: template.HTML(buf.String()),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.renderTemplate(w, "post.html", data); err != nil {
		slog.Warn("render template", "error", err)
	}
}

// API: Create post
func (s *Server) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	slug := strings.TrimSpace(r.FormValue("slug"))
	title := strings.TrimSpace(r.FormValue("title"))
	content := r.FormValue("content")
	summary := strings.TrimSpace(r.FormValue("summary"))
	publish := r.FormValue("publish") == "true"

	if slug == "" || title == "" {
		http.Error(w, "slug and title required", 400)
		return
	}

	var publishedAt *time.Time
	if publish {
		now := time.Now()
		publishedAt = &now
	}

	q := dbgen.New(s.DB)
	_, err := q.CreatePost(r.Context(), dbgen.CreatePostParams{
		Slug:        slug,
		Title:       title,
		Content:     content,
		Summary:     summary,
		PublishedAt: publishedAt,
	})
	if err != nil {
		slog.Error("create post", "error", err)
		http.Error(w, fmt.Sprintf("error: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	fmt.Fprintf(w, `{"ok":true,"slug":%q}`, slug)
}

func (s *Server) renderTemplate(w http.ResponseWriter, name string, data any) error {
	path := filepath.Join(s.TemplatesDir, name)
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		return fmt.Errorf("parse template %q: %w", name, err)
	}
	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("execute template %q: %w", name, err)
	}
	return nil
}

func (s *Server) setUpDatabase(dbPath string) error {
	wdb, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open db: %w", err)
	}
	s.DB = wdb
	if err := db.RunMigrations(wdb); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	return nil
}

func (s *Server) Serve(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.HandleIndex)
	mux.HandleFunc("GET /post/{slug}", s.HandlePost)
	mux.HandleFunc("POST /api/posts", s.HandleCreatePost)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(s.StaticDir))))
	slog.Info("starting server", "addr", addr)
	return http.ListenAndServe(addr, mux)
}
