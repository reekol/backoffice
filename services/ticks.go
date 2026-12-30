package services

import (
	"context"
	"sort"
	"strconv"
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
	LastExecutionAt *time.Time `json:"last_execution_at,omitempty"`
	ExecutionRunning bool       `json:"execution_running"`
	NextRunAt     time.Time  `json:"-"`
	NextExecutionAt *time.Time `json:"next_execution_at"`
	nextExecution func(context.Context, time.Time) *time.Time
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

	for i := range items {
		var dueAt *time.Time
		if items[i].nextExecution != nil {
			dueAt = items[i].nextExecution(ctx, now)
		} else {
			next := items[i].NextRunAt
			dueAt = &next
		}

		// The task can only start on a tick callback. Round its business due
		// time forward to the first callback start that can observe it as due.
		if dueAt != nil {
			pollInterval, err := time.ParseDuration(items[i].Every)
			if err == nil && pollInterval > 0 {
				pollAt := items[i].NextRunAt
				if pollAt.Before(now) {
					pollAt = pollAt.Add((now.Sub(pollAt)/pollInterval + 1) * pollInterval)
				}
				for pollAt.Before(*dueAt) {
					pollAt = pollAt.Add(pollInterval)
				}
				items[i].NextExecutionAt = &pollAt
			} else {
				items[i].NextExecutionAt = dueAt
			}
		} else {
			items[i].NextExecutionAt = nil
		}

		switch items[i].Name {
		case "currency-rate-fetch":
			value, err := currencySetting(ctx, "CurrencyApiUpdateIntervalSec")
			if err != nil {
				items[i].Configuration += " Current fetch interval: disabled (" + err.Error() + ")."
				continue
			}
			seconds, err := strconv.ParseInt(value, 10, 64)
			if err != nil || seconds <= 0 || seconds > int64((1<<63-1)/int64(time.Second)) {
				items[i].Configuration += " Current fetch interval: disabled (invalid CurrencyApiUpdateIntervalSec)."
			} else {
				items[i].Configuration += " Current fetch interval: " + value + " seconds."
			}
		case "invoice-status-midnight":
			days, err := invoicePastDuePeriodDays(ctx)
			if err != nil {
				items[i].Configuration += " Past-due grace period: unavailable (" + err.Error() + ")."
			} else {
				items[i].Configuration += " Past-due grace period: " + strconv.Itoa(days) + " days."
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items, now
}

func MarkTickExecutionStarted(ctx context.Context, name string) {
	startedAt := date.Now(ctx).UTC()
	tickStatusStore.Lock()
	current := tickStatusStore.items[name]
	current.LastExecutionAt = &startedAt
	current.ExecutionRunning = true
	tickStatusStore.items[name] = current
	tickStatusStore.Unlock()
}

func MarkTickExecutionFinished(name string) {
	tickStatusStore.Lock()
	current := tickStatusStore.items[name]
	current.ExecutionRunning = false
	tickStatusStore.items[name] = current
	tickStatusStore.Unlock()
}

func trackedTick(tick laravel.Tick, configuration string, nextExecution func(context.Context, time.Time) *time.Time) laravel.Tick {
	startedAt := time.Now().UTC()
	status := TickStatus{
		Name:          tick.Name,
		Every:         tick.Every.String(),
		Jitter:        tick.Jitter.String(),
		Immediately:   tick.Immediately,
		RunOnShutdown: tick.RunOnShutdown,
		Configuration: configuration,
		nextExecution: nextExecution,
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
			current.NextRunAt = finishedAt.Add(tick.Every)
			tickStatusStore.items[tick.Name] = current
			tickStatusStore.Unlock()
		}()
		return run(ctx)
	}
	return tick
}
