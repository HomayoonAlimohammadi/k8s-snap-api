package apiv2

import (
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
)

// Helper functions for working with protobuf types

// DurationToProto converts a Go time.Duration to a protobuf Duration
func DurationToProto(d time.Duration) *durationpb.Duration {
	return durationpb.New(d)
}

// ProtoToDuration converts a protobuf Duration to a Go time.Duration
func ProtoToDuration(d *durationpb.Duration) time.Duration {
	if d == nil {
		return 0
	}
	return d.AsDuration()
}
