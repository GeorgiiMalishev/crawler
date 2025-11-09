package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func main() {
	start := time.Now()
	cfg := Config{
		2,
		128,
		1000,
		time.Second * 6,
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	in, out := SetupWorkers(ctx, cfg)
	res := Crawl("https://habr.com/ru/feed/", in, out, cfg, ctx)
	fmt.Printf("%d urls scrapped succesfully\n", len(res))
	fmt.Println("time elapsed: ", time.Since(start))
}

type ParseIn struct {
	URL   string
	Depth int
}
type ParseOut struct {
	URL     string
	Urls    []string
	Title   string
	Content string
	Err     error
	Depth   int
}

type Config struct {
	Depth        int
	WorkersCount int
	MaxUrls      int
	Timeout      time.Duration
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
	res.Urls = urls
	return res
}

func Crawl(url string, in chan ParseIn, out chan ParseOut, cfg Config, ctx context.Context) []ParseOut {
	visitedUrls := make(map[string]struct{})
	in <- ParseIn{url, cfg.Depth}
	currentActiveTasks := 1
	result := make([]ParseOut, 0)
	for currentActiveTasks > 0 {
		var res ParseOut
		var ok bool
		select {
		case res, ok = <-out:
		case <-ctx.Done():
		}

		if !ok {
			break
		}
		currentActiveTasks--
		if res.Err != nil {
			continue
		}
		result = append(result, res)
		if res.Depth == 0 {
			continue
		}
		for _, url := range res.Urls {
			if _, ok := visitedUrls[url]; ok {
				continue
			}
			if currentActiveTasks > cfg.MaxUrls {
				break
			}
			currentActiveTasks++
			select {
			case in <- ParseIn{url, res.Depth - 1}:
			case <-ctx.Done():
			}
			visitedUrls[url] = struct{}{}
		}
	}

	close(in)
	return result
}

func SetupWorkers(ctx context.Context, cfg Config) (chan ParseIn, chan ParseOut) {
	in := make(chan ParseIn, cfg.MaxUrls)
	out := make(chan ParseOut, cfg.MaxUrls)
	go func() {
		wg := sync.WaitGroup{}
		for range cfg.WorkersCount {
			wg.Add(1)
			go ParseSiteWork(in, out, ctx, &wg)
		}
		wg.Wait()
		close(out)
	}()

	return in, out
}

func ParseSiteWork(in chan ParseIn, out chan ParseOut, ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case parseIn, ok := <-in:
			if !ok {
				return
			}
			select {
			case <-ctx.Done():
				return
			case out <- ParseSite(parseIn):
			}

		}
	}
}
