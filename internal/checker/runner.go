package checker

import (
	"context"
	"healtCli/internal/model"
	"sync"
	"time"
)

func runChecks(urls []string, out chan<- model.Result) {
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			out <- checkUrl(ctx, u)
		}(url)
	}
	wg.Wait()
}
