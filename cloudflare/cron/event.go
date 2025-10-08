package cron

import (
	"context"
	"time"

	"github.com/cdvelop/tinystring"
	"github.com/syumai/workers/internal/runtimecontext"
)

// Event represents information about the Cron that invoked this worker.
type Event struct {
	Cron          string
	ScheduledTime time.Time
}

func NewEvent(ctx context.Context) (*Event, error) {
	obj := runtimecontext.MustExtractTriggerObj(ctx)
	if obj.IsUndefined() {
		return nil, tinystring.Err("event is null")
	}

	scheduledTimeVal := obj.Get("scheduledTime").Float()
	return &Event{
		Cron:          obj.Get("cron").String(),
		ScheduledTime: time.Unix(int64(scheduledTimeVal)/1000, 0).UTC(),
	}, nil
}
