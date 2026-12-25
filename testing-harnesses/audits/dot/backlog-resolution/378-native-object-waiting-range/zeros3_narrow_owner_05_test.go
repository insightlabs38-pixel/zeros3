package main

// Exact owner test helper declarations extracted from zeros3_df144_test.go.
import (
	"testing"
)

func df144Small(t testing.TB, pass int64) {
	save, lag, rows := foldMinSave, foldLag, foldPassRows
	foldMinSave, foldLag, foldPassRows = 1, 2<<10, pass
	t.Cleanup(func() { foldMinSave, foldLag, foldPassRows = save, lag, rows })
}
