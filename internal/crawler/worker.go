package crawler

import (
	"context"
	"sync"
)

func SetupWorkers(ctx context.Context, cfg Config) (chan ParseIn, chan ParseOut) {
	in := make(chan ParseIn, cfg.WorkersCount*2)
	out := make(chan ParseOut, cfg.WorkersCount*2)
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
