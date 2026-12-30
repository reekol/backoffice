package services

import (
	"context"
	"sort"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
)

type TickStatus struct {
	Name          string     `json:"name"`
	Every         string     `json:"every"`
	Jitter        string     `json:"jitter"`
	Immediately   bool       `json:"immediately"`
	RunOnShutdown bool       `json:"run_on_shutdown"`
	Configuration string     `json:"configuration"`
	LastRunAt     *time.Time `json:"last_run_at,omitempty"`
	NextRunAt     time.Time  `json:"next_run_at"`
}

var tickStatusStore = struct {
	sync.RWMutex
	items map[string]TickStatus
}{items: make(map[string]TickStatus)}

func Ticks() []laravel.Tick {
	return []laravel.Tick{
		CurrencyRateFetchTick(),
		InvoiceStatusTick(),
	}
}

func RunningTicks(ctx context.Context) ([]TickStatus, time.Time) {
	now := date.Now(ctx).UTC()

	tickStatusStore.RLock()
	items := make([]TickStatus, 0, len(tickStatusStore.items))
	for _, item := range tickStatusStore.items {
		items = append(items, item)
	}
	tickStatusStore.RUnlock()

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, now
}

func trackedTick(tick laravel.Tick, configuration string) laravel.Tick {
	startedAt := time.Now().UTC()
	status := TickStatus{
		Name:          tick.Name,
		Every:         tick.Every.String(),
		Jitter:        tick.Jitter.String(),
		Immediately:   tick.Immediately,
		RunOnShutdown: tick.RunOnShutdown,
		Configuration: configuration,
		NextRunAt:     startedAt.Add(tick.Every),
	}
	if tick.Immediately {
		status.NextRunAt = startedAt
	}

	tickStatusStore.Lock()
	tickStatusStore.items[tick.Name] = status
	tickStatusStore.Unlock()

	run := tick.Run
	tick.Run = func(ctx context.Context) (err error) {
		defer func() {
			finishedAt := date.Now(ctx).UTC()
			tickStatusStore.Lock()
			current := tickStatusStore.items[tick.Name]
			current.LastRunAt = &finishedAt
			current.NextRunAt = finishedAt.Add(tick.Every)
			tickStatusStore.items[tick.Name] = current
			tickStatusStore.Unlock()
		}()
		return run(ctx)
	}
	return tick
}
