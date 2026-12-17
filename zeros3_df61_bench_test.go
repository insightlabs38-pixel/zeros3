package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

// df61Corpus returns up to max regular files under root (sorted paths).
func df61Corpus(t *testing.T, root string, max int) map[string][]byte {
	t.Helper()
	var paths []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			paths = append(paths, p)
		}
		return nil
	})
	sort.Strings(paths)
	out := map[string][]byte{}
	for _, p := range paths {
		if len(out) >= max {
			break
		}
		b, err := os.ReadFile(p)
		if err != nil || len(b) == 0 || len(b) > 4<<20 {
			continue
		}
		out[strings.TrimPrefix(p, root+"/")] = b
	}
	return out
}

type df61Costs struct {
	files, alloc, apparent                            int64
	packs, segs, records, payload, rechdr, idx, fixed int64
	other                                             map[string][2]int64
}

func df61Measure(t *testing.T, dir string) df61Costs {
	t.Helper()
	c := df61Costs{other: map[string][2]int64{}}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		fi, _ := os.Stat(p)
		st := fi.Sys().(*syscall.Stat_t)
		c.files++
		c.alloc += st.Blocks * 512
		c.apparent += fi.Size()
		rel, _ := filepath.Rel(dir, p)
		top := strings.SplitN(rel, "/", 2)[0]
		switch {
		case strings.HasSuffix(p, packFileSuffix) || strings.HasSuffix(p, segFileSuffix) || strings.HasSuffix(p, segFileSuffixV2):
			if !strings.HasSuffix(p, packFileSuffix) {
				c.segs++
				sc, err := scanSegmentFile(p)
				mustOK(t, err)
				for _, e := range sc.entries {
					c.records++
					c.payload += int64(e.stored)
					c.rechdr += e.recHdr()
				}
				c.fixed += packHeaderSize
				if sc.sealed {
					c.idx += int64(len(sc.entries)) * packIndexEntrySize
					c.fixed += packFooterSize
				}
				return nil
			}
			c.packs++
			_, entries, err := verifyPackFile(p)
			mustOK(t, err)
			for _, e := range entries {
				c.records++
				c.payload += int64(e.stored)
				c.rechdr += e.recHdr()
			}
			c.idx += int64(len(entries)) * packIndexEntrySize
			c.fixed += packHeaderSize + packFooterSize
		default:
			v := c.other[top]
			v[0] += fi.Size()
			v[1] += st.Blocks * 512
			c.other[top] = v
		}
		return nil
	})
	return c
}

func (c df61Costs) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "files=%d alloc=%d apparent=%d packs=%d segs=%d records=%d payload=%d rechdr=%d idx=%d fixed=%d",
		c.files, c.alloc, c.apparent, c.packs, c.segs, c.records, c.payload, c.rechdr, c.idx, c.fixed)
	keys := make([]string, 0, len(c.other))
	for k := range c.other {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, " %s=%d/%d", k, c.other[k][0], c.other[k][1])
	}
	return b.String()
}

func df61CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// TestDF61CostMap: ZEROS3_DF61_CORPUS=<dir>|synth:<n>:<size> ZEROS3_DF61_N=<files>
// ZEROS3_DF61_MAINT=1 also runs online and full maintenance.
func TestDF61CostMap(t *testing.T) {
	root := os.Getenv("ZEROS3_DF61_CORPUS")
	if root == "" {
		t.Skip("set ZEROS3_DF61_CORPUS")
	}
	n := 5000
	fmt.Sscan(os.Getenv("ZEROS3_DF61_N"), &n)
	var corpus map[string][]byte
	if strings.HasPrefix(root, "synth:") {
		var cnt, size int
		fmt.Sscanf(root, "synth:%d:%d", &cnt, &size)
		corpus = map[string][]byte{}
		for i := range cnt {
			corpus[fmt.Sprintf("s/%06d", i)] = p1cBody(i, size)
		}
	} else {
		corpus = df61Corpus(t, root, n)
	}
	keys := make([]string, 0, len(corpus))
	logical := int64(0)
	for k, b := range corpus {
		keys = append(keys, k)
		logical += int64(len(b))
	}
	sort.Strings(keys)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	c0, w0 := df61CPU(), time.Now()
	for _, k := range keys {
		_, err := s.PutObject("b", k, corpus[k], "application/octet-stream", nil)
		mustOK(t, err)
	}
	putCPU, putWall := df61CPU()-c0, time.Since(w0)
	mustOK(t, s.Close())
	c0, w0 = df61CPU(), time.Now()
	s, err = OpenStore(dir)
	mustOK(t, err)
	openCPU, openWall := df61CPU()-c0, time.Since(w0)
	c0, w0 = df61CPU(), time.Now()
	for _, k := range keys {
		_, got, err := s.GetObject("b", k)
		if err != nil || len(got) != len(corpus[k]) {
			t.Fatalf("%s: %v", k, err)
		}
	}
	getCPU, getWall := df61CPU()-c0, time.Since(w0)
	mustOK(t, s.Close())
	t.Logf("objects=%d logical=%d putCPU=%v putWall=%v openCPU=%v openWall=%v getCPU=%v getWall=%v", len(corpus), logical,
		putCPU.Round(time.Millisecond), putWall.Round(time.Millisecond), openCPU.Round(time.Microsecond), openWall.Round(time.Microsecond),
		getCPU.Round(time.Millisecond), getWall.Round(time.Millisecond))
	t.Logf("after-put  %v", df61Measure(t, dir))
	if os.Getenv("ZEROS3_DF61_MAINT") == "" {
		return
	}
	s = b4OpenMaint(t, dir)
	rep, err := s.maintainOnline(context.Background(), defaultMaintOptions())
	mustOK(t, err)
	mustOK(t, s.Close())
	t.Logf("online-maint scan=%dms %v", rep.ScanMS, df61Measure(t, dir))
	df52Maintain(t, dir, repackOptions{})
	t.Logf("after-maint %v", df61Measure(t, dir))
}
