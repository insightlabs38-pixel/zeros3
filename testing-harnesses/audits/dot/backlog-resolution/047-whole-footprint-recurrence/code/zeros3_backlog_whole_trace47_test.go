//go:build backloglab

package main

import (
	"os"
	"testing"
)

func TestBacklogWholeTrace47(t *testing.T) {
	if os.Getenv("ZEROS3_BACKLOG_WHOLE_CORPUS") != "" {
		TestBacklogWholeCostSource(t)
	} else {
		TestBacklogPlanBudgetEconomics(t)
	}
	t.Logf("whole visits=%d eligible=%d exact repeat same read=%d across reads=%d sampled unit visits=%d same read units=%d across read units=%d",
		backlogWholeTraceCalls.Load(), backlogWholeTraceEligible.Load(), backlogWholeTraceWithin.Load(), backlogWholeTraceAcross.Load(),
		backlogWholeTraceUnits.Load(), backlogWholeTraceWithinUnits.Load(), backlogWholeTraceAcrossUnits.Load())
}
