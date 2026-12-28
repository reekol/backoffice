package realtime

import "sync"

type Change struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
}

type Hub struct {
	mu          sync.Mutex
	subscribers map[chan Change]struct{}
}

var defaultHub = &Hub{subscribers: make(map[chan Change]struct{})}

func Subscribe() (<-chan Change, func()) {
	ch := make(chan Change, 16)
	defaultHub.mu.Lock()
	defaultHub.subscribers[ch] = struct{}{}
	defaultHub.mu.Unlock()

	return ch, func() {
		defaultHub.mu.Lock()
		delete(defaultHub.subscribers, ch)
		close(ch)
		defaultHub.mu.Unlock()
	}
}

func Publish(resource, action string) {
	if resource == "" {
		return
	}
	change := Change{Resource: resource, Action: action}
	defaultHub.mu.Lock()
	defer defaultHub.mu.Unlock()

	for subscriber := range defaultHub.subscribers {
		select {
		case subscriber <- change:
		default:
			// A slow browser should not block model writes. A full buffer is
			// replaced by the newest event, which is sufficient for a refresh.
			select {
			case <-subscriber:
			default:
			}
			select {
			case subscriber <- change:
			default:
			}
		}
	}
}
