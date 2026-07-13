package oschina_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/oschina-cli/oschina"
)

// jsonAPIResponse builds a standard OSChina JSON API list envelope.
func jsonAPIResponse(result any) []byte {
	env := map[string]any{
		"code":   0,
		"msg":    "success",
		"result": result,
	}
	b, _ := json.Marshal(env)
	return b
}

func newJSONTestClient(ts *httptest.Server) *oschina.Client {
	cfg := oschina.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return oschina.NewClient(cfg)
}

func TestProjects(t *testing.T) {
	projects := []map[string]any{
		{
			"id":           int64(12345),
			"name":         "EasyExcel",
			"description":  "快速、简单地读写Excel",
			"lang":         "Java",
			"license":      "Apache-2.0",
			"url":          "https://gitee.com/easyexcel/easyexcel",
			"stared_count": int64(28000),
			"forked_count": int64(6500),
			"recommend":    1,
		},
		{
			"id":           int64(67890),
			"name":         "Hutool",
			"description":  "A set of Java utility classes",
			"lang":         "Java",
			"license":      "MIT",
			"url":          "https://gitee.com/dromara/hutool",
			"stared_count": int64(30000),
			"forked_count": int64(8000),
			"recommend":    0,
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/api/project/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse(projects))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	items, err := c.Projects(context.Background(), 0, 1, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("want 2 projects, got %d", len(items))
	}
	if items[0].Name != "EasyExcel" {
		t.Errorf("name = %q", items[0].Name)
	}
	if items[0].StarCount != 28000 {
		t.Errorf("star_count = %d", items[0].StarCount)
	}
	if !items[0].IsRecommend {
		t.Error("is_recommend should be true")
	}
	if items[1].IsRecommend {
		t.Error("second item is_recommend should be false")
	}
	if items[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", items[0].Rank)
	}
}

func TestProjectsLimit(t *testing.T) {
	projects := []map[string]any{
		{"id": int64(1), "name": "A", "stared_count": int64(10)},
		{"id": int64(2), "name": "B", "stared_count": int64(20)},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse(projects))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	items, err := c.Projects(context.Background(), 0, 1, 20, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 project (limit=1), got %d", len(items))
	}
}

func TestBlog(t *testing.T) {
	posts := []map[string]any{
		{
			"id":           int64(55001),
			"title":        "Go 并发模型解析",
			"author":       "goexpert",
			"body":         "本文介绍 Go 的并发模型...",
			"viewCount":    int64(3400),
			"commentCount": 8,
			"pubDate":      "2024-03-10 10:00:00",
			"url":          "https://my.oschina.net/goexpert/blog/55001",
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/api/blog/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse(posts))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	items, err := c.Blog(context.Background(), 1, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 blog post, got %d", len(items))
	}
	if items[0].Title != "Go 并发模型解析" {
		t.Errorf("title = %q", items[0].Title)
	}
	if items[0].Author != "goexpert" {
		t.Errorf("author = %q", items[0].Author)
	}
	if items[0].ViewCount != 3400 {
		t.Errorf("view_count = %d", items[0].ViewCount)
	}
	if items[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", items[0].Rank)
	}
}

func TestQuestions(t *testing.T) {
	questions := []map[string]any{
		{
			"id":          int64(88001),
			"title":       "如何在 Go 中使用 goroutine?",
			"author":      "newbie",
			"viewCount":   int64(1200),
			"answerCount": 3,
			"status":      2,
			"pubDate":     "2024-02-20 14:30:00",
		},
		{
			"id":          int64(88002),
			"title":       "Python 虚拟环境最佳实践",
			"author":      "pydev",
			"viewCount":   int64(800),
			"answerCount": 0,
			"status":      1,
			"pubDate":     "2024-02-21 09:00:00",
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/api/question/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse(questions))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	items, err := c.Questions(context.Background(), 1, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("want 2 questions, got %d", len(items))
	}
	if items[0].Title != "如何在 Go 中使用 goroutine?" {
		t.Errorf("title = %q", items[0].Title)
	}
	if !items[0].IsSolved {
		t.Error("first question should be solved (status=2)")
	}
	if items[1].IsSolved {
		t.Error("second question should not be solved (status=1)")
	}
	if items[0].AnswerCount != 3 {
		t.Errorf("answer_count = %d, want 3", items[0].AnswerCount)
	}
}

func TestTranslate(t *testing.T) {
	articles := []map[string]any{
		{
			"id":           int64(9901),
			"title":        "Kubernetes 生产实践指南",
			"author":       "translator_a",
			"body":         "本文翻译自 Kubernetes Best Practices...",
			"commentCount": 5,
			"pubDate":      "2024-01-15 08:00:00",
			"url":          "https://www.oschina.net/translate/9901",
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/api/translate/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse(articles))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	items, err := c.Translate(context.Background(), 1, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 translate item, got %d", len(items))
	}
	if items[0].Title != "Kubernetes 生产实践指南" {
		t.Errorf("title = %q", items[0].Title)
	}
	if items[0].CommentCount != 5 {
		t.Errorf("comment_count = %d, want 5", items[0].CommentCount)
	}
	if items[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", items[0].Rank)
	}
}

func TestProjectsQueryParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonAPIResponse([]any{}))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	c.Projects(context.Background(), 17, 2, 15, 0)
	if !strings.Contains(gotQuery, "lang=17") {
		t.Errorf("query %q missing lang=17", gotQuery)
	}
	if !strings.Contains(gotQuery, "page=2") {
		t.Errorf("query %q missing page=2", gotQuery)
	}
	if !strings.Contains(gotQuery, "pageSize=15") {
		t.Errorf("query %q missing pageSize=15", gotQuery)
	}
}

func TestBlogInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json at all"))
	}))
	defer srv.Close()

	c := newJSONTestClient(srv)
	_, err := c.Blog(context.Background(), 1, 20, 0)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
