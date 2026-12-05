package main

import "testing"

var ma34FreshWindow *repIRwindow

func BenchmarkMA34FreshWindow(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		ma34FreshWindow = new(repIRwindow)
	}
}
