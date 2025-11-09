package crawler

import "time"

type Config struct {
	Depth        int
	WorkersCount int
	Ratelimit    int
	Timeout      time.Duration
}

func SetupConfig(depth, workersCount, rateLimit int, timeout time.Duration) {
}
