package main

const checked4484 = true

func set4484(g bool) { ma4484Gate = g }
func count4484(reset bool) int64 {
	if reset {
		ma4484Calls.Store(0)
	}
	return ma4484Calls.Load()
}
