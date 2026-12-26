package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeHCDecisionBound1870(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZS_DOT_LZ4_1870")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1870/data"
	}
	manifest, e := os.ReadFile(filepath.Join(dir, "..", "manifest.json"))
	ok(e)
	var m struct {
		LibVersion int
		Rows       []struct {
			Name, File, RawSHA, PackedSHA string
			Level, Block, Length          int
		}
	}
	ok(json.Unmarshal(manifest, &m))
	if len(m.Rows) != 48 {
		t.Fatal("fixture count", len(m.Rows))
	}
	type fixture struct {
		name  string
		level int
		raw   []byte
		packs [][]byte
	}
	var fs []*fixture
	idx := map[string]*fixture{}
	for _, r := range m.Rows {
		key := fmt.Sprintf("%s/%d", r.Name, r.Level)
		f := idx[key]
		if f == nil {
			raw, e := os.ReadFile(filepath.Join(dir, r.Name+".raw"))
			ok(e)
			f = &fixture{r.Name, r.Level, raw, nil}
			idx[key] = f
			fs = append(fs, f)
		}
		b, e := os.ReadFile(filepath.Join(dir, r.File))
		ok(e)
		if r.Block != len(f.packs) || fmt.Sprintf("%x", sha256.Sum256(b)) != r.PackedSHA || fmt.Sprintf("%x", sha256.Sum256(f.raw[r.Block*r.Length:(r.Block+1)*r.Length])) != r.RawSHA {
			t.Fatal("fixture identity", r.File)
		}
		f.packs = append(f.packs, b)
	}
	type result struct {
		seq         []hcLz4z3Seq
		aborted, ok bool
	}
	run := func(f *fixture, stock, ext bool, targets [][]hcLz4z3Seq) ([]result, *hcLz4z3_hcState) {
		h := new(hcLz4z3_hcState)
		var rs []result
		for k := range f.packs {
			start, end := k*65536, (k+1)*65536
			if k > 0 && ext {
				h.src = f.raw[:end]
				d := min(65536, start)
				if lim := uint32(start-d) + hcLz4z3_hcStart; h.next < lim {
					h.next = lim
				}
				if d >= 4 {
					h.insert(start - 3)
				}
				h.next, h.pfx, h.dlow = uint32(start)+hcLz4z3_hcStart, start, start-d
			}
			var target []hcLz4z3Seq
			if targets != nil {
				target = targets[k]
			}
			var s []hcLz4z3Seq
			var ab, yes bool
			if stock {
				s, ab, yes = stockHCRun1870(h, f.raw[:end], start, f.level, target, k > 0)
			} else {
				s, ab, yes = hcLz4z3_hcRun(h, f.raw[:end], start, f.level, target, k > 0)
			}
			rs = append(rs, result{s, ab, yes})
			if ab {
				break
			} // no later state is valid after a prefix early stop
		}
		return rs, h
	}
	sameState := func(a, b *hcLz4z3_hcState) bool {
		return a.hash == b.hash && a.hstamp == b.hstamp && a.chain == b.chain && a.gen == b.gen && a.next == b.next && a.attempts == b.attempts && a.pa == b.pa && a.swap == b.swap && a.pfx == b.pfx && a.dlow == b.dlow
	}
	for _, f := range fs {
		t.Run(fmt.Sprintf("%s-%d", f.name, f.level), func(t *testing.T) {
			var targets [][]hcLz4z3Seq
			for k, p := range f.packs {
				start, end := k*65536, (k+1)*65536
				got, seq, e := hcLz4z3DecodeH(p, f.raw[:start], 65536, hcLz4z3Limits{})
				ok(e)
				if !bytes.Equal(got, f.raw[start:end]) {
					t.Fatal("actual producer decode")
				}
				targets = append(targets, seq)
			}
			for _, ext := range []bool{false, true} {
				if ext && len(f.packs) == 1 {
					continue
				}
				old, a := run(f, true, ext, nil)
				next, b := run(f, false, ext, nil)
				if !reflect.DeepEqual(old, next) || !sameState(a, b) {
					t.Fatal("native result or carried state diverged")
				}
				external := 0
				for k, r := range next {
					if !r.ok || r.aborted {
						t.Fatal("complete native profile")
					}
					start, end := k*65536, (k+1)*65536
					p, e := hcLz4z3BuildH(f.raw[:start], f.raw[start:end], r.seq)
					ok(e)
					got, _, e := hcLz4z3DecodeH(p, f.raw[:start], 65536, hcLz4z3Limits{})
					ok(e)
					if !bytes.Equal(got, f.raw[start:end]) {
						t.Fatal("native exact body")
					}
					if bytes.Equal(p, f.packs[k]) {
						external++
					}
				}
				// Actual external producer sequences also serve as the native optional
				// prefix oracle. Its early refusal and carried state must remain exact.
				x, ha := run(f, true, ext, targets)
				y, hb := run(f, false, ext, targets)
				if !reflect.DeepEqual(x, y) || !sameState(ha, hb) {
					t.Fatal("prefix refusal/state")
				}
				t.Logf("case=%s level=%d ext=%t blocks=%d exact_external=%d lib=%d", f.name, f.level, ext, len(f.packs), external, m.LibVersion)
				for pair := range 3 {
					for arm := range 2 {
						stock := (pair+arm)%2 == 0
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						rs, _ := run(f, stock, ext, nil)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&z)
						if !reflect.DeepEqual(rs, next) {
							t.Fatal("panel")
						}
						t.Logf("case=%s level=%d ext=%t stock=%t pair=%d wall=%v alloc=%d", f.name, f.level, ext, stock, pair, elapsed, z.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
