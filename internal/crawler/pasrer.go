package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Parser struct {
	client *http.Client
	ctx    context.Context
}

type ParseIn struct {
	URL   string
	Depth int
}

type ParseOut struct {
	URL     string
	URLs    []string
	Title   string
	Content string
	Err     error
	Depth   int
}

func ParseSite(in ParseIn) ParseOut {
	res := ParseOut{URL: in.URL, Depth: in.Depth}
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", in.URL, nil)
	if err != nil {
		res.Err = err
		return res
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		res.Err = err
		return res
	}
	if resp.StatusCode != 200 {
		res.Err = fmt.Errorf("err status %d", resp.StatusCode)
		return res
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		res.Err = err
		return res
	}
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		res.Err = err
		return res
	}
	title := doc.Find("title").First().Text()
	var urls []string
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists && strings.HasPrefix(href, "http") {
			urls = append(urls, href)
		}
	})
	res.Content = string(content)
	res.Title = title
	res.URLs = urls
	return res
}
