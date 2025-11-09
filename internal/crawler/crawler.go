package crawler

import "context"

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
		for _, url := range res.URLs {
			if _, ok := visitedUrls[url]; ok {
				continue
			}
			if currentActiveTasks > cfg.WorkersCount*2 {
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
