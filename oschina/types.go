package oschina

import (
	"fmt"
	"strconv"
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
