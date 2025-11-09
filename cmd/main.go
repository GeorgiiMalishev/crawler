package main

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/crawler"
)

func main() {
	start := time.Now()
	cfg := crawler.Config{
		2,
		128,
		1000,
		time.Second * 6,
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	in, out := crawler.SetupWorkers(ctx, cfg)
	res := crawler.Crawl("https://habr.com/ru/feed/", in, out, cfg, ctx)
	fmt.Printf("%d urls scrapped succesfully\n", len(res))
	fmt.Println("time elapsed: ", time.Since(start))
}
