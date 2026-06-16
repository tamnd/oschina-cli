package oschina

import (
	"fmt"
	"strconv"
	"strings"
)

// oschinaResponse is the top-level XML envelope returned by the news API.
type oschinaResponse struct {
	NewsList struct {
		Items []wireNews `xml:"news"`
	} `xml:"newslist"`
}

// wireNews is a single news item as returned by the XML API.
type wireNews struct {
	ID           string `xml:"id"`
	Title        string `xml:"title"`
	Body         string `xml:"body"`
	CommentCount string `xml:"commentCount"`
	Author       string `xml:"author"`
	PubDate      string `xml:"pubDate"`
}

// NewsItem is the domain type emitted by the news command.
type NewsItem struct {
	Rank     int    `json:"rank"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Comments int    `json:"comments"`
	Body     string `json:"body"`
	PubDate  string `json:"pub_date"`
	URL      string `json:"url"`
}

// newsItemURL constructs the canonical OSChina news URL from an article ID.
// The <url> field in the XML API is always empty; we build it from the ID.
func newsItemURL(id string) string {
	return fmt.Sprintf("https://www.oschina.net/news/show?id=%s", id)
}

// wireToNewsItem converts a wire news item into a domain NewsItem.
func wireToNewsItem(w wireNews, rank int) NewsItem {
	comments, _ := strconv.Atoi(w.CommentCount)
	return NewsItem{
		Rank:     rank,
		ID:       w.ID,
		Title:    w.Title,
		Author:   w.Author,
		Comments: comments,
		Body:     w.Body,
		PubDate:  w.PubDate,
		URL:      newsItemURL(w.ID),
	}
}

// Project is an open-source project from the OSChina project directory.
type Project struct {
	Rank        int    `json:"rank"`
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	License     string `json:"license"`
	GitURL      string `json:"git_url"`
	StarCount   int64  `json:"star_count"`
	ForkCount   int64  `json:"fork_count"`
	IsRecommend bool   `json:"is_recommend"`
	URL         string `json:"url"`
}

// wireProject is the JSON wire format for a project from the OSChina API.
type wireProject struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Lang        string `json:"lang"`
	License     string `json:"license"`
	GitURL      string `json:"url"`
	StarCount   int64  `json:"stared_count"`
	ForkCount   int64  `json:"forked_count"`
	Recommend   int    `json:"recommend"`
}

func wireToProject(w wireProject, rank int) Project {
	gitURL := w.GitURL
	if strings.HasPrefix(gitURL, "http") && !strings.Contains(gitURL, "oschina.net") {
		// external git URL is fine
	}
	return Project{
		Rank:        rank,
		ID:          w.ID,
		Name:        w.Name,
		Description: w.Description,
		Language:    w.Lang,
		License:     w.License,
		GitURL:      gitURL,
		StarCount:   w.StarCount,
		ForkCount:   w.ForkCount,
		IsRecommend: w.Recommend > 0,
		URL:         fmt.Sprintf("https://www.oschina.net/p/%d", w.ID),
	}
}

// BlogPost is a blog article from OSChina.
type BlogPost struct {
	Rank         int    `json:"rank"`
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	Summary      string `json:"summary"`
	ViewCount    int64  `json:"view_count"`
	CommentCount int    `json:"comment_count"`
	PublishedAt  string `json:"published_at"`
	URL          string `json:"url"`
}

// wireBlog is the JSON wire format for a blog post from the OSChina API.
type wireBlog struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	Body         string `json:"body"`
	ViewCount    int64  `json:"viewCount"`
	CommentCount int    `json:"commentCount"`
	PubDate      string `json:"pubDate"`
	URL          string `json:"url"`
}

func wireToBlog(w wireBlog, rank int) BlogPost {
	u := w.URL
	if u == "" {
		u = fmt.Sprintf("https://www.oschina.net/blog/%d", w.ID)
	}
	// Use body as summary if available (truncate to 200 chars)
	summary := w.Body
	if len([]rune(summary)) > 200 {
		runes := []rune(summary)
		summary = string(runes[:197]) + "..."
	}
	return BlogPost{
		Rank:         rank,
		ID:           w.ID,
		Title:        w.Title,
		Author:       w.Author,
		Summary:      summary,
		ViewCount:    w.ViewCount,
		CommentCount: w.CommentCount,
		PublishedAt:  w.PubDate,
		URL:          u,
	}
}

// OschinaQuestion is a Q&A question from OSChina.
type OschinaQuestion struct {
	Rank        int    `json:"rank"`
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	ViewCount   int64  `json:"view_count"`
	AnswerCount int    `json:"answer_count"`
	IsSolved    bool   `json:"is_solved"`
	PublishedAt string `json:"published_at"`
	URL         string `json:"url"`
}

// wireQuestion is the JSON wire format for a question from the OSChina API.
type wireQuestion struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	ViewCount   int64  `json:"viewCount"`
	AnswerCount int    `json:"answerCount"`
	Status      int    `json:"status"`
	PubDate     string `json:"pubDate"`
}

func wireToQuestion(w wireQuestion, rank int) OschinaQuestion {
	return OschinaQuestion{
		Rank:        rank,
		ID:          w.ID,
		Title:       w.Title,
		Author:      w.Author,
		ViewCount:   w.ViewCount,
		AnswerCount: w.AnswerCount,
		IsSolved:    w.Status == 2,
		PublishedAt: w.PubDate,
		URL:         fmt.Sprintf("https://www.oschina.net/question/show?id=%d", w.ID),
	}
}

// TranslateItem is a translated tech article from OSChina.
type TranslateItem struct {
	Rank         int    `json:"rank"`
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	Summary      string `json:"summary"`
	CommentCount int    `json:"comment_count"`
	PublishedAt  string `json:"published_at"`
	URL          string `json:"url"`
}

// wireTranslate is the JSON wire format for a translate item from the OSChina API.
type wireTranslate struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Author       string `json:"author"`
	Body         string `json:"body"`
	CommentCount int    `json:"commentCount"`
	PubDate      string `json:"pubDate"`
	URL          string `json:"url"`
}

func wireToTranslate(w wireTranslate, rank int) TranslateItem {
	u := w.URL
	if u == "" {
		u = fmt.Sprintf("https://www.oschina.net/translate/%d", w.ID)
	}
	summary := w.Body
	if len([]rune(summary)) > 200 {
		runes := []rune(summary)
		summary = string(runes[:197]) + "..."
	}
	return TranslateItem{
		Rank:         rank,
		ID:           w.ID,
		Title:        w.Title,
		Author:       w.Author,
		Summary:      summary,
		CommentCount: w.CommentCount,
		PublishedAt:  w.PubDate,
		URL:          u,
	}
}
