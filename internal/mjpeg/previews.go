package mjpeg

import (
	"context"
	"net/url"
	"time"

	"github.com/AlexxIT/go2rtc/internal/app"
	"github.com/AlexxIT/go2rtc/internal/streams"
	"github.com/AlexxIT/go2rtc/pkg/core"
)

func initPreviews() {
	var cfg struct {
		Previews struct {
			Interval string `yaml:"interval"`
		} `yaml:"previews"`
	}

	app.LoadConfig(&cfg)

	interval := core.ParseDuration(cfg.Previews.Interval, 0)
	if interval <= 0 {
		return
	}

	app.Info["previews_interval"] = int(interval.Seconds())

	// wait for the other modules to finish Init before opening streams
	time.AfterFunc(2*time.Second, func() {
		refreshPreviews()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			refreshPreviews()
		}
	})
}

func refreshPreviews() {
	names := streams.GetAllNames()
	for _, name := range names {
		stream := streams.Get(name)
		if stream == nil {
			continue
		}

		query := url.Values{"src": {name}}

		b, err := fetchFrame(context.Background(), stream, query, nil)
		if err != nil {
			log.Warn().Err(err).Str("src", name).Msg("[mjpeg] preview")
			continue
		}

		cacheSet(query, b)
	}
}
