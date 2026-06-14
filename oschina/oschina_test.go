package oschina_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/oschina-cli/oschina"
)

const mockNewsXML = `<?xml version="1.0" encoding="UTF-8"?>
<oschina>
  <catalog>0</catalog>
  <newsCount>0</newsCount>
  <pagesize>10</pagesize>
  <newslist>
    <news>
      <id>457833</id>
      <title><![CDATA[野火IM 1.4.8 已经发布，即时通讯系统]]></title>
      <body><![CDATA[野火IM是一个简洁、易用的即时通讯系统。]]></body>
      <commentCount>5</commentCount>
      <author>Gitee快讯</author>
      <authorid>4759197</authorid>
      <pubDate>2026-06-13 10:22:36</pubDate>
      <url></url>
      <newstype></newstype>
    </news>
    <news>
      <id>457834</id>
      <title><![CDATA[OpenJDK 25 发布]]></title>
      <body><![CDATA[OpenJDK 25 主要新特性介绍。]]></body>
      <commentCount>12</commentCount>
      <author>编辑组</author>
      <authorid>100</authorid>
      <pubDate>2026-06-13 09:00:00</pubDate>
      <url></url>
      <newstype></newstype>
    </news>
  </newslist>
</oschina>`

func newTestClient(ts *httptest.Server) *oschina.Client {
	cfg := oschina.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return oschina.NewClient(cfg)
}

func TestNewsSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "latest", 1, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewsLatestParsesResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.News(context.Background(), "latest", 1, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}

	it := items[0]
	if it.Rank != 1 {
		t.Errorf("rank = %d, want 1", it.Rank)
	}
	if it.ID != "457833" {
		t.Errorf("id = %q, want 457833", it.ID)
	}
	if it.Title != "野火IM 1.4.8 已经发布，即时通讯系统" {
		t.Errorf("title = %q", it.Title)
	}
	if it.Author != "Gitee快讯" {
		t.Errorf("author = %q", it.Author)
	}
	if it.Comments != 5 {
		t.Errorf("comments = %d, want 5", it.Comments)
	}
	if it.PubDate != "2026-06-13 10:22:36" {
		t.Errorf("pub_date = %q", it.PubDate)
	}
	if it.URL != "https://www.oschina.net/news/show?id=457833" {
		t.Errorf("url = %q", it.URL)
	}

	it2 := items[1]
	if it2.Rank != 2 {
		t.Errorf("second item rank = %d, want 2", it2.Rank)
	}
	if it2.Comments != 12 {
		t.Errorf("second item comments = %d, want 12", it2.Comments)
	}
}

func TestNewsLimitTruncates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.News(context.Background(), "latest", 1, 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1 (limit=1)", len(items))
	}
}

func TestNewsURLConstructed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.News(context.Background(), "top", 1, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if !strings.HasPrefix(it.URL, "https://www.oschina.net/news/show?id=") {
			t.Errorf("unexpected url format: %q", it.URL)
		}
	}
}

func TestNewsRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	cfg := oschina.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := oschina.NewClient(cfg)

	start := time.Now()
	_, err := c.News(context.Background(), "latest", 1, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestNewsBadXML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("this is not xml"))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "latest", 1, 10, 0)
	if err == nil {
		t.Fatal("expected error for invalid XML, got nil")
	}
}

func TestNewsQueryParams(t *testing.T) {
	var gotURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.RawQuery
		_, _ = w.Write([]byte(mockNewsXML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.News(context.Background(), "top", 2, 15, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotURL, "type=top") {
		t.Errorf("query %q missing type=top", gotURL)
	}
	if !strings.Contains(gotURL, "p=2") {
		t.Errorf("query %q missing p=2", gotURL)
	}
	if !strings.Contains(gotURL, "pageSize=15") {
		t.Errorf("query %q missing pageSize=15", gotURL)
	}
}
