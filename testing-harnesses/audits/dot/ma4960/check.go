package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"syscall"
	"testing"
)

type Store struct {
	root  string
	space spaceGate
}
type packUsage struct {
	tier                 tier
	LiveBytes, overhead  int64
	LiveRecords, Records int
	Size                 int64
}

const (
	packRecordBytes = 96
	packHeaderSize  = 16
	packFooterSize  = 64
)

func (u packUsage) fullyDead() bool { return u.Records > 0 && u.LiveRecords == 0 }

type MaintReport struct {
	PacksDeferred                           int
	DeferredSourceBytes, RewriteSourceBytes int64
	SpaceDeferred                           int
}

func dev(t *testing.T, p string) uint64 {
	t.Helper()
	var v syscall.Stat_t
	if e := syscall.Stat(p, &v); e != nil {
		t.Fatal(e)
	}
	return uint64(v.Dev)
}
func TestMA4960DeviceHeadroom(t *testing.T) {
	root := t.TempDir()
	fs := dev(t, root)
	for _, k := range []tier{tierHot, tierWarm, tierCold} {
		packs := tierPackDir(root, k)
		tmp := filepath.Join(tierRoot(root, k), "tmp")
		for _, p := range []string{packs, tmp} {
			if e := os.MkdirAll(p, 0700); e != nil {
				t.Fatal(e)
			}
			if d := dev(t, p); d != fs {
				t.Fatalf("fixture tier %v uses dev %d, root is %d", k, d, fs)
			}
		}
	}
	scratch := dev(t, "/tmp")
	if scratch == fs {
		t.Logf("this runner's /tmp also lies on device %d; primary three-tier check still valid", fs)
	}
	t.Logf("actual test directories: every tier pack/stage path device %d; /tmp control device %d", fs, scratch)
	const m = 1 << 20
	u := func(k tier, n int64) packUsage {
		if n == 0 {
			return packUsage{tier: k, Records: 1, Size: 8 * m}
		}
		return packUsage{tier: k, Records: 3, LiveRecords: 1, Size: 8 * m, LiveBytes: n*m - packRecordBytes - packFooterSize - packHeaderSize}
	}
	var cases = []struct {
		name             string
		dom              [numTiers]tier
		rows             []packUsage
		budget           []int64
		inflight, failAt int64
		overstock        bool
		wantSpace        int
	}{
		{"same", [numTiers]tier{0, 0, 0}, []packUsage{u(0, 6), u(1, 6), u(2, 0)}, []int64{10, 10}, 0, 0, true, 1},
		{"separate", [numTiers]tier{0, 1, 2}, []packUsage{u(0, 6), u(1, 6), u(2, 0)}, []int64{10, 10}, 0, 0, false, 0},
		{"moving", [numTiers]tier{0, 0, 0}, []packUsage{u(0, 4), u(2, 2), u(1, 2), u(1, 0)}, []int64{10, 7, 11}, 2, 0, false, 1},
		{"error", [numTiers]tier{0, 0, 0}, []packUsage{u(0, 6), u(2, 6), u(1, 6)}, []int64{10, 10, 10}, 0, 2, true, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantPaths := []string{}
			for _, r := range c.rows {
				if !r.fullyDead() {
					wantPaths = append(wantPaths, tierPackDir(root, r.tier))
				}
			}
			run := func(guard bool) ([]packUsage, MaintReport, []string) {
				var trace []string
				g := &Store{root: root, space: spaceGate{floor: 4 * m}}
				g.space.inflight.Store(c.inflight * m)
				g.space.statfs = func(p string) (int64, int64, error) {
					trace = append(trace, p)
					k := len(trace) - 1
					if int64(k+1) == c.failAt {
						return 0, 0, syscall.EIO
					}
					return (c.budget[k] + 1) * m, 1 << 40, nil
				}
				rep := MaintReport{RewriteSourceBytes: int64(len(c.rows)) * 8 * m}
				in := slices.Clone(c.rows)
				if guard {
					return g.maintFitSpaceDomain(c.dom, in, &rep), rep, trace
				}
				return g.maintFitSpace(in, &rep), rep, trace
			}
			a, ar, at := run(false)
			b, br, bt := run(true)
			if !reflect.DeepEqual(at, wantPaths) || !reflect.DeepEqual(bt, wantPaths) {
				t.Fatal("changed stat order or skipped enabled check")
			}
			if br.SpaceDeferred != c.wantSpace || br.PacksDeferred != c.wantSpace || br.DeferredSourceBytes != int64(c.wantSpace)*8*m {
				t.Fatalf("unexpected deferral %+v", br)
			}
			if c.name == "separate" && (!slices.Equal(a, b) || ar != br) {
				t.Fatal("different-device placebo changed")
			}
			if c.overstock && len(a) <= len(b) {
				t.Fatal("same-domain selector did not avoid double-use fixture")
			}
			if c.name == "same" && (len(a) != 3 || len(b) != 2 || !b[1].fullyDead()) {
				t.Fatal("did not retain fully-dead unit")
			}
			t.Log(fmt.Sprintf("MA4960 %s stock=%d/domain=%d checks=%d stockDeferred=%d/domainDeferred=%d", c.name, len(a), len(b), len(bt), ar.SpaceDeferred, br.SpaceDeferred))
		})
	}
}
