package main

import (
	"reflect"
	"testing"
)

// TestQ60PanicFrameStackObject pins the Q60-1 repair. On go1.22 through at
// least go1.27.5 the runtime holds _panic.sp and _panic.fp as pointers, and a
// frame boundary is also the address of the first stack-passed argument of the
// callee. While a panic runs a frame's deferred calls, the stack scan therefore
// treats a dead, address-taken argument that starts at that boundary as live
// and marks the stale (already freed) objects it still names: "found pointer
// to free object", "found bad pointer in Go heap" or SIGSEGV in the GC
// (go.dev/issue/82394, go.dev/issue/82917; fixed for go1.28, backports open).
// repack's reachability result, passed by value, was exactly such an argument
// (TestP3_RepackCrashPointsWithPipelinedStaging under GOGC=5; DF79 README and
// DF79/code/q60repro). Maintenance passes with deferred cleanup that crash
// tests unwind by panic take it by pointer instead.
func TestQ60PanicFrameStackObject(t *testing.T) {
	want := reflect.TypeFor[*reachabilityResult]()
	for name, fn := range map[string]any{
		"repack":           (*Store).repack,
		"rebalance":        (*Store).rebalance,
		"summarizeTargets": (*Store).summarizeTargets,
	} {
		if got := reflect.TypeOf(fn).In(1); got != want {
			t.Errorf("%s takes its reachability result as %v: a by-value argument with deferred cleanup on a panic path reopens Q60-1", name, got)
		}
	}
}
