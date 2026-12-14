package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
)

type ma3147Part struct {
	side remoteSidecar
	want []byte
}
type ma3147Group struct {
	key                  string
	lo, hi, size, useful int64
	parts                []ma3147Part
}

func ma3147Ranges(parts []ma3147Part, capBytes int64) []ma3147Group {
	var out []ma3147Group
	for _, p := range parts {
		x := p.side
		lo, hi := x.Offset+packHeaderSize, x.Offset+x.IndexOffset
		if len(out) != 0 {
			last := &out[len(out)-1]
			gap := lo - last.hi
			useful := last.useful + hi - lo
			if x.Key == last.key && x.ObjectSize == last.size && gap >= 0 && gap <= 16<<10 && hi-last.lo <= capBytes && (hi-last.lo)-useful <= useful/100 {
				last.hi, last.useful = hi, useful
				last.parts = append(last.parts, p)
				continue
			}
		}
		out = append(out, ma3147Group{x.Key, lo, hi, x.ObjectSize, hi - lo, []ma3147Part{p}})
	}
	return out
}
func TestMA3147SignedBundleTransport(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	backend := newDF22Remote(t)
	dir, bodies := df22Store(t, 12, 1_200_000)
	df22Init(t, dir, backend, "ma3147")
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	ver := s.formatSnapshot().StoreFormatVersion
	files, e := listPackInventory(dir, ver)
	mustOK(t, e)
	local := map[string][]byte{}
	for _, f := range files {
		if f.t != tierCold {
			continue
		}
		_, _, err := verifyPackFile(f.path)
		mustOK(t, err)
		b, err := os.ReadFile(f.path)
		mustOK(t, err)
		local[f.path] = b
	}
	o := DefaultRemoteOffloadOptions()
	o.Apply, o.BundleBelow, o.BundleTarget = true, 2<<20, 5<<20
	off, e := s.remoteOffload(o)
	mustOK(t, e)
	if off.Bundles == 0 {
		t.Fatal("no actual bundle")
	}
	_, e = listPackInventory(dir, ver)
	mustOK(t, e)
	var all []ma3147Part
	for _, f := range files {
		if rb := remoteBodyAt(f.path); rb != nil {
			a := rb.side
			raw := local[f.path]
			if a.IndexOffset <= packHeaderSize || a.IndexOffset > int64(len(raw)) {
				t.Fatal("unexpected original member length")
			}
			all = append(all, ma3147Part{a, raw[packHeaderSize:a.IndexOffset]})
		}
	}
	slices.SortFunc(all, func(a, b ma3147Part) int {
		if a.side.Key < b.side.Key {
			return -1
		}
		if a.side.Key > b.side.Key {
			return 1
		}
		if a.side.Offset < b.side.Offset {
			return -1
		}
		if a.side.Offset > b.side.Offset {
			return 1
		}
		return 0
	})
	if len(all) != off.Packs || len(all) < 8 {
		t.Fatal("missing member inventory")
	}
	var sparse []ma3147Part
	for i, p := range all {
		if i%2 == 0 {
			sparse = append(sparse, p)
		}
	}
	rs, e := remoteStoreFor(dir)
	mustOK(t, e)
	count := 0
	for _, caseName := range []string{"full", "sparse"} {
		parts := all
		if caseName == "sparse" {
			parts = sparse
		}
		var reference int64
		for _, capBytes := range []int64{0, 2 << 20, 4 << 20, 8 << 20} {
			groups := ma3147Ranges(parts, capBytes)
			before := rs.snapshot()
			exact := 0
			var useful int64
			for _, g := range groups {
				b := make([]byte, g.hi-g.lo)
				mustOK(t, rs.readAtCtx(context.Background(), g.key, g.size, b, g.lo, false))
				for _, p := range g.parts {
					lo := p.side.Offset + packHeaderSize - g.lo
					if !bytes.Equal(b[lo:lo+int64(len(p.want))], p.want) {
						t.Fatal("fresh grouped body differs")
					}
					useful += int64(len(p.want))
					exact++
				}
			}
			got := remoteStatsDelta(rs.snapshot(), before)
			if exact != len(parts) || got.GetBytes < useful || got.GetBytes-useful > useful/100 {
				t.Fatal("range accounting or gap budget changed")
			}
			if capBytes == 0 {
				reference = got.Gets
			}
			if caseName == "full" && capBytes == 8<<20 && got.Gets >= reference {
				t.Fatal("real bundle could not group the full scope")
			}
			if caseName == "sparse" && got.Gets != reference {
				t.Fatal("unexpected sparse gathering across an unrequested member")
			}
			t.Logf("MA3147_LANE selection=%s cap=%d members=%d groups=%d gets=%d useful=%d received=%d", caseName, capBytes, exact, len(groups), got.Gets, useful, got.GetBytes)
			count += exact
		}
	}
	full, e := scrubSealedPacks(dir, ver, 0, 2, "")
	mustOK(t, e)
	if full.IssueCount != 0 || full.Packs == 0 {
		t.Fatal(fmt.Sprint("failed real scrub after transport", full.IssueCount))
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	df22ReadAll(t, s, bodies)
	t.Logf("MA3147 exact signed member bodies=%d", count)
}
