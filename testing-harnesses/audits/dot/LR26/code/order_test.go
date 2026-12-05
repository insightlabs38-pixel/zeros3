//go:build linux && amd64

package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"testing"
)

// A post-screen locality diagnostic; not a replacement for the frozen
// uniform/cache-disabled profile. A fresh test process pins the row-cache policy.
func TestLR26QueryShape(t *testing.T) {
	const n = 131072
	d := t.TempDir()
	df18Fixture(t, d, df18Spec{Records: n, PackRecords: 1024, DupPermille: 125, Seed: 2629})
	capNow, e := strconv.Atoi(os.Getenv("LR26_LIMIT"))
	if e != nil || capNow < 0 {
		t.Fatal("set LR26_LIMIT")
	}
	df21Resident(t, capNow)
	s := df21Open(t, d)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = df21Open(t, d)
	defer s.Close()
	noCache := os.Getenv("ZEROS3_LOCATOR_ROW_CACHE_KIB") == "0"
	lr26Meta(t, s, "locality-reopen")
	var mixed []lr26Probe
	for _, profile := range []string{"old", "recent", "miss", "mixed", "ordered"} {
		rnd := rand.New(rand.NewPCG(2629, 36))
		var probes []lr26Probe
		for i := 0; i < 768; i++ {
			ix := rnd.IntN(n)
			exists := true
			switch profile {
			case "old":
				ix = ix % (n / 16)
			case "recent":
				ix = n - n/16 + ix%(n/16)
			case "miss":
				ix += n
				exists = false
			case "mixed", "ordered":
				exists = i%4 != 0
				if !exists {
					ix += n
				}
			}
			probes = append(probes, lr26Probe{df18Digest(ix), exists})
		}
		if profile == "mixed" {
			mixed = slices.Clone(probes)
		}
		if profile == "ordered" {
			if !slices.Equal(probes, mixed) {
				t.Fatal("query set changed")
			}
			slices.SortFunc(probes, func(a, b lr26Probe) int { return bytes.Compare(a.k[:], b.k[:]) })
		}
		name := fmt.Sprintf("%s-cacheoff=%t", profile, noCache)
		lr26ProbePerf(t, s, probes, name, false)
		if noCache {
			lr26ProbePerf(t, s, probes, name, true)
		}
	}
}
