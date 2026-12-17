package main

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"
)

type packInfo struct{ path string }
type packState struct {
	packs []packInfo
	gone  []bool
}

func (st *packState) isGone(i uint32) bool { return st.gone[i] }

type packUsage struct {
	idx  int32
	data int64
}

func (u packUsage) livePhysical() int64 { return u.data }

type MaintReport struct{ RemoteCleanObjects int }
type sidecar struct {
	Key              string
	Size, ObjectSize int64
}
type remoteBody struct{ side sidecar }

var registry map[string]*remoteBody

func remoteBodyAt(p string) *remoteBody { return registry[p] }

type probeFileInfo struct{ at time.Time }

func (f probeFileInfo) ModTime() time.Time { return f.at }
func (f probeFileInfo) Name() string       { return "" }
func (f probeFileInfo) Size() int64        { return 0 }
func (f probeFileInfo) Mode() os.FileMode  { return 0 }
func (f probeFileInfo) IsDir() bool        { return false }
func (f probeFileInfo) Sys() any           { return nil }

func ma4954CPU(t *testing.T) int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		t.Fatal(e)
	}
	return u.Utime.Nano() + u.Stime.Nano()
}
func TestMA4954Bookkeeping(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	age := []os.FileInfo{probeFileInfo{now.Add(-5 * 24 * time.Hour)}, probeFileInfo{now.Add(-30 * 24 * time.Hour)}, probeFileInfo{now.Add(-52 * 24 * time.Hour)}, probeFileInfo{now.Add(time.Hour)}}
	arms := []func(*remoteCleaning, *packState, []packUsage, *MaintReport, time.Time, func(string) (os.FileInfo, error)) map[int32]bool{ma4954Stock, ma4954Presized, ma4954Linked, ma4954Stock}
	for _, shape := range []struct{ count, width, every int }{{512, 1, 1}, {8192, 1, 1}, {8192, 4, 1}, {8192, 13, 1}, {32768, 1, 1}, {32768, 8, 1}, {32768, 1, 131}} {
		name := fmt.Sprintf("n%d_g%d_step%d", shape.count, shape.width, shape.every)
		t.Run(name, func(t *testing.T) {
			registry = make(map[string]*remoteBody)
			st := &packState{packs: make([]packInfo, shape.count), gone: make([]bool, shape.count)}
			positions := make(map[string]int, shape.count)
			var us []packUsage
			groups := make(map[int]string)
			for i := range st.packs {
				p := strconv.Itoa(i)
				positions[p] = i
				st.packs[i].path = p
				st.gone[i] = i%113 == 0
				if i%shape.every == 0 || i%3 == 0 && st.gone[i] {
					g := i / shape.every / shape.width
					if _, ok := groups[g]; !ok {
						groups[g] = fmt.Sprintf("object-%d", g)
					}
					registry[p] = &remoteBody{side: sidecar{groups[g], 1 << 20, int64(shape.width) << 20}}
				}
				if i%9 != 7 {
					us = append(us, packUsage{int32(i), int64(340_000 + i%137*5500)})
				}
			}
			c := remoteCleaning{StorageGBMonth: .021, ReadGB: .008, MinStorageDays: 14, GetPer1000: .0001}
			expectOrder := make([]int, 0, len(registry))
			for i, p := range st.packs {
				if !st.gone[i] && registry[p.path] != nil {
					expectOrder = append(expectOrder, i)
				}
			}
			checkPos := 0
			stat := func(p string) (os.FileInfo, error) {
				i, ok := positions[p]
				if !ok || checkPos >= len(expectOrder) || i != expectOrder[checkPos] {
					t.Fatalf("changed stat order at %d path=%s", checkPos, p)
				}
				checkPos++
				if i%43 == 0 {
					return nil, os.ErrNotExist
				}
				return age[i%4], nil
			}
			var wantRep MaintReport
			want := ma4954Stock(&c, st, us, &wantRep, now, stat)
			if checkPos != len(expectOrder) || len(want) != len(expectOrder) {
				t.Fatal("incomplete inventory")
			}
			for r := 0; r < 8; r++ {
				for j := 0; j < 4; j++ {
					arm := (r + j) % 4
					checkPos = 0
					var rep MaintReport
					var first, last runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&first)
					cpu := ma4954CPU(t)
					ts := time.Now()
					got := arms[arm](&c, st, us, &rep, now, stat)
					ns := time.Since(ts).Nanoseconds()
					cpu = ma4954CPU(t) - cpu
					runtime.ReadMemStats(&last)
					if !maps.Equal(want, got) || rep != wantRep || checkPos != len(expectOrder) {
						t.Fatalf("different outcome for arm=%d: selected=%d/%d stats=%d/%d", arm, rep.RemoteCleanObjects, wantRep.RemoteCleanObjects, checkPos, len(expectOrder))
					}
					t.Logf("MA4954 shape=%s r=%d arm=%d count=%d selected=%d alloc=%d cpu_ns=%d ns=%d", name, r, arm, len(want), rep.RemoteCleanObjects, last.TotalAlloc-first.TotalAlloc, cpu, ns)
				}
			}
		})
	}
}
