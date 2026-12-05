package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The child owns the runtime globals and the lifetime of followSoftLimit.
func TestMA56SoftLimitRuntimeChild(t *testing.T) {
	if os.Getenv("MA56_POLICY_CHILD") == "" {
		t.Skip("runtime follower child")
	}
	const bound = 32 << 20
	s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}, {Name: "/gc/gogc:percent"}, {Name: "/gc/cycles/automatic:gc-cycles"}}
	debug.SetMemoryLimit(bound)
	runtime.GC()
	metrics.Read(s)
	live, raw, cycles := s[0].Value.Uint64(), s[1].Value.Uint64(), s[2].Value.Uint64()
	go followSoftLimit(bound)
	time.Sleep(350 * time.Millisecond)
	got := debug.SetMemoryLimit(-1)
	for i := 0; i < 96; i++ {
		b := make([]byte, (1<<20)+(i&1))
		for k := 0; k < len(b); k += 4096 {
			b[k] = byte(i + k)
		}
		runtime.KeepAlive(b)
	}
	metrics.Read(s)
	rss, _ := os.ReadFile("/proc/self/status")
	var peak string
	for _, l := range strings.Split(string(rss), "\n") {
		if strings.HasPrefix(l, "VmHWM:") {
			peak = strings.TrimSpace(strings.TrimPrefix(l, "VmHWM:"))
		}
	}
	fmt.Printf("MA56POLICY setting=%s input=%d signed=%d initial_live=%d bound=%d effective=%d automatic_gc=%d peak_rss=%s\n", os.Getenv("GOGC"), raw, int64(raw), live, bound, got, s[2].Value.Uint64()-cycles, peak)
	if got != bound {
		t.Fatalf("expected the retained floor while live heap fits: got=%d want=%d", got, bound)
	}
}

func TestMA56SoftLimitRuntime(t *testing.T) {
	for _, value := range []string{"off", "0", "25", "100"} {
		t.Run(value, func(t *testing.T) {
			c := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMA56SoftLimitRuntimeChild$", "-test.v")
			c.Env = append(os.Environ(), "GOGC="+value, "GOMEMLIMIT=off", "MA56_POLICY_CHILD=1", "GOMAXPROCS=1")
			output, err := c.CombinedOutput()
			t.Logf("\n%s", output)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMA56SoftLimitCLI(t *testing.T) {
	if os.Getenv("MA56_CLI_CHILD") != "" {
		runAuthority(os.Args[len(os.Args)-4:])
		return
	}
	for _, tc := range []struct {
		name string
		mib  int64
		env  string
		want string
	}{
		{"largest", math.MaxInt64 >> 20, "", "no such file"},
		{"overflow", (math.MaxInt64 >> 20) + 1, "", "max-memory-mib is too large"},
		{"wrap-to-zero", (math.MaxInt64 >> 20) + 1 + (1 << 43), "", "max-memory-mib is too large"},
		{"explicit-env-wins", (math.MaxInt64 >> 20) + 1, "64MiB", "no such file"},
		{"disabled", 0, "", "no such file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMA56SoftLimitCLI$", "--", "index-status", "-store", t.TempDir(), "-max-memory-mib="+strconv.FormatInt(tc.mib, 10))
			c.Env = append(os.Environ(), "MA56_CLI_CHILD=1", "GOMEMLIMIT="+tc.env, "GOGC=25")
			output, err := c.CombinedOutput()
			t.Logf("MA56CLI case=%s output=%s", tc.name, output)
			if err == nil || !strings.Contains(string(output), tc.want) {
				t.Fatalf("expected refusal %q, got error=%v output=%q", tc.want, err, output)
			}
		})
	}
}
