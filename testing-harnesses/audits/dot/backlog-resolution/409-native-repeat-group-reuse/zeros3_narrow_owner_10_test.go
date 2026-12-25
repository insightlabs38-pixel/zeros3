package main

// Exact owner test helper declarations extracted from zeros3_df72_test.go.
import (
	"time"
)

func df72TestOpts() MaintOptions {
	o := defaultMaintOptions()
	o.Wait = 20 * time.Second
	return o
}
