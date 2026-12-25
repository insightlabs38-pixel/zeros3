package main

// Exact owner test helper declarations extracted from zeros3_df33_test.go.

func df33ResetDicts() {
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
}
