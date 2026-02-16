package checker

import (
	"healtCli/internal/model"
	"time"
)

var services = []string{
	"https://google.com",
	"https://github.com",
	"https://stackoverflow.com",
}

func Start() chan model.Result {
	out := make(chan model.Result)

	go func() {
		ticker := time.NewTicker(5 * time.Second)

		for {
			runChecks(services, out)
			<-ticker.C
		}
	}()
	return out
}
