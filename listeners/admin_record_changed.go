package listeners

import (
	"context"

	"github.com/tungstengo/tungsten/admin"

	"app/realtime"
)

// OnAdminRecordChanged covers writes made by Tungsten, including imports,
// actions, and trash/restore operations that do not emit model lifecycle events.
func OnAdminRecordChanged(_ context.Context, event admin.RecordChanged) error {
	realtime.Publish(event.Resource, event.Action)
	return nil
}
