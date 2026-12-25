package main

// Exact owner test helper declarations extracted from zeros3_df135_test.go.
import (
	"testing"
)

func dfPackDeflate(t testing.TB) {
	packStaticRecords, packNumeric = false, false
	t.Cleanup(func() { packStaticRecords, packNumeric = true, true })
}
