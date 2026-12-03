//go:build f16ot

package main

// Correctness tests for the F16 OT-1 prototype: a model-checked random workload with flushes,
// compactions, clean reopens and simulated process cuts; crash injection at every publication
// and deletion boundary; and refusal of damaged files.

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func otTestOpts() otOptions {
	o := otDefaults()
	o.MemFlush = 96 << 10
	o.BlobTarget = 512 << 10
	o.InlineMax = 8 << 10
	o.ValueBlock = 4 << 10
	o.MetaBlock = 1 << 10
	o.NoSync = true // file state is what a process cut leaves; fsync placement is checked by review
	return o
}

type otVer struct {
	tomb bool
	data []byte
}

// otModel is the reference: every retained version of every key, newest first.
type otModel map[string][]otVer

func (m otModel) current(k string) ([]byte, bool) {
	v := m[k]
	if len(v) == 0 || v[0].tomb {
		return nil, false
	}
	return v[0].data, true
}

func (m otModel) clone() otModel {
	c := otModel{}
	for k, v := range m {
		c[k] = slices.Clone(v)
	}
	return c
}

func otGen(r *rand.Rand, pool [][]byte, large bool) []byte {
	if !large {
		if r.IntN(3) == 0 && len(pool) > 0 {
			return pool[r.IntN(len(pool))] // exact duplicate body
		}
		b := make([]byte, r.IntN(3000))
		for i := range b {
			b[i] = byte('a' + r.IntN(6))
		}
		return b
	}
	// large: shared base with local edits so CDC chunks repeat across objects
	n := 40<<10 + r.IntN(300<<10)
	b := make([]byte, n)
	base := rand.New(rand.NewPCG(7, 7))
	for i := range b {
		b[i] = byte(base.Uint32())
	}
	for range 1 + r.IntN(4) {
		p := r.IntN(n)
		for i := p; i < min(n, p+64); i++ {
			b[i] = byte(r.Uint32())
		}
	}
	return b
}

func otCheck(t *testing.T, s *otStore, m otModel, ctx string) {
	t.Helper()
	if err := otCheckErr(s, m); err != nil {
		t.Fatalf("%s: %v", ctx, err)
	}
}

func otCheckErr(s *otStore, m otModel) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var live []string
	for _, k := range keys {
		want, ok := m.current(k)
		_, got, err := s.Get("b", k)
		switch {
		case !ok && !errors.Is(err, errOTNotFound):
			return fmt.Errorf("%s should be absent: err=%v", k, err)
		case ok && err != nil:
			return fmt.Errorf("%s: %v", k, err)
		case ok && !bytes.Equal(got, want):
			return fmt.Errorf("%s content mismatch (%d vs %d bytes)", k, len(got), len(want))
		}
		if ok {
			live = append(live, k)
			if len(want) > 10 {
				off, n := int64(len(want)/3), int64(len(want)/3)
				rg, err := s.GetRange("b", k, off, n)
				if err != nil || !bytes.Equal(rg, want[off:off+n]) {
					return fmt.Errorf("%s range: %v", k, err)
				}
			}
		}
		vs, err := s.Versions("b", k)
		if err != nil {
			return fmt.Errorf("versions %s: %v", k, err)
		}
		if len(vs) != len(m[k]) {
			return fmt.Errorf("%s has %d versions, want %d", k, len(vs), len(m[k]))
		}
		for i, v := range vs {
			if v.Deleted != m[k][i].tomb || !v.Deleted && v.SHA256 != sha256.Sum256(m[k][i].data) {
				return fmt.Errorf("%s version %d differs", k, i)
			}
		}
	}
	// paginated listing with an odd page size, and a prefix listing
	var listed []string
	after := ""
	for {
		pg, trunc, err := s.List("b", "", after, 7)
		if err != nil {
			return err
		}
		listed = append(listed, pg...)
		if !trunc {
			break
		}
		after = pg[len(pg)-1]
	}
	if !slices.Equal(listed, live) {
		return fmt.Errorf("list has %d keys, want %d", len(listed), len(live))
	}
	pl, _, err := s.List("b", "k1", "", 1<<20)
	if err != nil {
		return err
	}
	var want []string
	for _, k := range live {
		if strings.HasPrefix(k, "k1") {
			want = append(want, k)
		}
	}
	if !slices.Equal(pl, want) {
		return fmt.Errorf("prefix list %v want %v", pl, want)
	}
	return nil
}

// TestF16OTModel drives random operations against the reference model.
func TestF16OTModel(t *testing.T) {
	for seed := range uint64(8) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(seed, 16))
			dir := t.TempDir()
			opt := otTestOpts()
			if seed%2 == 1 {
				opt.Codec = otCodecLZRC
			}
			if seed%3 == 2 {
				opt.KeepLog = true
			}
			opt.Dict = seed >= 2
			if seed >= 6 {
				opt.ValueBlock = 0 // OT-1b direct records
			}
			s, err := otOpen(dir, opt)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.CreateBucket("b"); err != nil {
				t.Fatal(err)
			}
			m := otModel{}
			var pool [][]byte
			for step := range 900 {
				k := fmt.Sprintf("k%d/%03d", r.IntN(3), r.IntN(60))
				switch op := r.IntN(100); {
				case op < 55:
					b := otGen(r, pool, r.IntN(10) == 0)
					if len(b) < 4096 {
						pool = append(pool, b)
					}
					if _, err := s.Put("b", k, b, "text/plain", map[string]string{"step": fmt.Sprint(step)}); err != nil {
						t.Fatal(err)
					}
					m[k] = append([]otVer{{data: b}}, m[k]...)
				case op < 70:
					_, ok := m.current(k)
					err := s.Delete("b", k)
					if ok != (err == nil) {
						t.Fatalf("delete %s: model live=%v err=%v", k, ok, err)
					}
					if ok {
						m[k] = append([]otVer{{tomb: true}}, m[k]...)
					}
				case op < 75:
					if err := s.Flush(); err != nil {
						t.Fatal(err)
					}
				case op < 79:
					keep := r.IntN(3)
					if _, err := s.Compact(otRetention{KeepVersions: keep}); err != nil {
						t.Fatal(err)
					}
					if keep > 0 {
						for k, v := range m {
							if len(v) > keep {
								m[k] = v[:keep]
							}
						}
					}
				case op < 83:
					if err := s.Close(); err != nil {
						t.Fatal(err)
					}
					if s, err = otOpen(dir, opt); err != nil {
						t.Fatal(err)
					}
				case op < 88:
					s.Abandon() // process cut after the last acknowledged commit
					if s, err = otOpen(dir, opt); err != nil {
						t.Fatalf("reopen after cut: %v", err)
					}
				default:
					if _, _, err := s.Head("b", k); err != nil && !errors.Is(err, errOTNotFound) {
						t.Fatal(err)
					}
				}
				if step%150 == 149 {
					otCheck(t, s, m, fmt.Sprintf("seed %d step %d", seed, step))
				}
			}
			if _, err := s.Compact(otRetention{KeepVersions: 1}); err != nil {
				t.Fatal(err)
			}
			for k, v := range m {
				m[k] = v[:1]
			}
			otCheck(t, s, m, "final")
			if _, _, err := s.Verify(); err != nil {
				t.Fatal(err)
			}
			// a fully compacted store holds exactly one run; every blob file has live chunks
			s.Close()
			s, err = otOpen(dir, opt)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.runs) > 1 {
				t.Fatalf("%d runs after compaction and close", len(s.runs))
			}
			otCheck(t, s, m, "final reopen")
			s.Close()
		})
	}
}

// TestF16OTCrash cuts the process at each boundary of each publishing operation and checks that
// reopen yields either the state before or the state after the operation, never a mixture, and
// never loses an acknowledged write.
func TestF16OTCrash(t *testing.T) {
	points := []string{"wal-written", "wal-synced", "run-written", "manifest-written", "manifest-published", "compact-written"}
	ops := []string{"put-small", "put-large", "delete", "flush", "compact", "create-bucket"}
	for _, op := range ops {
		for _, pt := range points {
			for nth := 1; nth <= 2; nth++ {
				t.Run(op+"/"+pt+"/"+fmt.Sprint(nth), func(t *testing.T) {
					dir := t.TempDir()
					opt := otTestOpts()
					s, err := otOpen(dir, opt)
					if err != nil {
						t.Fatal(err)
					}
					s.CreateBucket("b")
					r := rand.New(rand.NewPCG(1, 2))
					m := otModel{}
					for i := range 40 {
						k := fmt.Sprintf("k%d/%02d", i%3, i%25)
						b := otGen(r, nil, i%9 == 0)
						if _, err := s.Put("b", k, b, "", nil); err != nil {
							t.Fatal(err)
						}
						m[k] = append([]otVer{{data: b}}, m[k]...)
						if i == 20 {
							s.Flush()
						}
					}
					s.Delete("b", "k0/00")
					m["k0/00"] = append([]otVer{{tomb: true}}, m["k0/00"]...)
					before := m.clone()
					after := m.clone()
					hit := 0
					s.hook = func(p string) error {
						if p == pt {
							hit++
							if hit == nth {
								return errors.New("cut")
							}
						}
						return nil
					}
					var opErr error
					switch op {
					case "put-small":
						b := []byte("fresh small body")
						_, opErr = s.Put("b", "k1/new", b, "", nil)
						after["k1/new"] = []otVer{{data: b}}
					case "put-large":
						b := otGen(r, nil, true)
						_, opErr = s.Put("b", "k2/big", b, "", nil)
						after["k2/big"] = []otVer{{data: b}}
					case "delete":
						opErr = s.Delete("b", "k1/01")
						after["k1/01"] = append([]otVer{{tomb: true}}, after["k1/01"]...)
					case "flush":
						opErr = s.Flush()
					case "compact":
						_, opErr = s.Compact(otRetention{KeepVersions: 1})
						for k, v := range after {
							after[k] = v[:1]
						}
					case "create-bucket":
						opErr = s.CreateBucket("c")
					}
					s.Abandon()
					s2, err := otOpen(dir, opt)
					if err != nil {
						t.Fatalf("reopen: %v", err)
					}
					defer s2.Close()
					if _, _, err := s2.Verify(); err != nil {
						t.Fatalf("verify: %v", err)
					}
					if opErr == nil {
						otCheck(t, s2, after, "acknowledged")
						return
					}
					// unacknowledged: either state is acceptable; find which
					eb, ea := otCheckErr(s2, before), otCheckErr(s2, after)
					if eb != nil && ea != nil {
						t.Fatalf("state is neither before (%v) nor after (%v)", eb, ea)
					}
					// the store accepts writes after recovery
					if _, err := s2.Put("b", "k0/zz", []byte("after recovery"), "", nil); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

// TestF16OTDamage checks that damaged files are refused or reported, never served as good data
// and never resolved by falling back to an older version.
func TestF16OTDamage(t *testing.T) {
	build := func(t *testing.T, direct ...bool) (string, otOptions, otModel) {
		dir := t.TempDir()
		opt := otTestOpts()
		if len(direct) > 0 {
			opt.ValueBlock, opt.Dict, opt.Codec = 0, true, otCodecLZRC
		}
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		s.CreateBucket("b")
		m := otModel{}
		r := rand.New(rand.NewPCG(3, 3))
		for i := range 60 {
			k := fmt.Sprintf("k%d/%02d", i%2, i%30)
			b := otGen(r, nil, i%10 == 0)
			s.Put("b", k, b, "", nil)
			m[k] = append([]otVer{{data: b}}, m[k]...)
			if i == 29 {
				s.Flush() // older versions in run 1, newer in run 2
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		return dir, opt, m
	}
	flip := func(t *testing.T, path string, off int64) {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if off < 0 {
			off += int64(len(b))
		}
		b[off] ^= 0x40
		os.WriteFile(path, b, 0o644)
	}
	newestRun := func(t *testing.T, dir string) (string, *otRun) {
		s, err := otOpen(dir, otTestOpts())
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		r := s.runs[0]
		return r.path, &otRun{vals: r.vals, metas: r.metas, vstart: r.vstart, vend: r.vend}
	}
	t.Run("value-direct", func(t *testing.T) {
		dir, opt, m := build(t, true)
		p, r := newestRun(t, dir)
		if len(r.vals) != 0 || r.vend <= r.vstart {
			t.Fatalf("direct run has %d value blocks, section %d..%d", len(r.vals), r.vstart, r.vend)
		}
		for _, off := range []int64{r.vstart + 3, (r.vstart + r.vend) / 2, r.vend - 2} {
			flip(t, p, off)
		}
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		bad := 0
		for k := range m {
			want, ok := m.current(k)
			_, got, err := s.Get("b", k)
			if errors.Is(err, errOTCorrupt) {
				bad++
				continue
			}
			if ok && (err != nil || !bytes.Equal(got, want)) {
				t.Fatalf("%s served wrong data: %v", k, err)
			}
		}
		if bad == 0 {
			t.Fatal("damage not detected on read")
		}
		if _, _, err := s.Verify(); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("verify: %v", err)
		}
		if _, err := s.Compact(otRetention{}); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("compaction over damaged record: %v", err)
		}
	})

	t.Run("value-block", func(t *testing.T) {
		dir, opt, m := build(t)
		p, r := newestRun(t, dir)
		flip(t, p, r.vals[0].off+3)
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		bad := 0
		for k := range m {
			want, ok := m.current(k)
			_, got, err := s.Get("b", k)
			if errors.Is(err, errOTCorrupt) {
				bad++
				continue
			}
			if ok && (err != nil || !bytes.Equal(got, want)) {
				t.Fatalf("%s served wrong data: %v", k, err)
			}
		}
		if bad == 0 {
			t.Fatal("damage not detected on read")
		}
		if _, _, err := s.Verify(); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("verify: %v", err)
		}
	})
	t.Run("meta-block-no-fallback", func(t *testing.T) {
		dir, opt, m := build(t)
		p, r := newestRun(t, dir)
		flip(t, p, r.metas[0].off+2)
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for k := range m {
			want, ok := m.current(k)
			_, got, err := s.Get("b", k)
			if errors.Is(err, errOTCorrupt) {
				continue
			}
			if ok != (err == nil) || ok && !bytes.Equal(got, want) {
				t.Fatalf("%s: older version or wrong state served after meta damage: %v", k, err)
			}
		}
		if _, _, err := s.List("b", "", "", 1000); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("list over damaged block: %v", err)
		}
	})
	t.Run("run-tail", func(t *testing.T) {
		dir, opt, _ := build(t)
		p, _ := newestRun(t, dir)
		flip(t, p, -70)
		if _, err := otOpen(dir, opt); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("open: %v", err)
		}
	})
	t.Run("run-missing", func(t *testing.T) {
		dir, opt, _ := build(t)
		p, _ := newestRun(t, dir)
		os.Remove(p)
		if _, err := otOpen(dir, opt); err == nil {
			t.Fatal("open succeeded without a named run")
		}
	})
	t.Run("blob", func(t *testing.T) {
		dir, opt, m := build(t)
		bs, _ := filepath.Glob(filepath.Join(dir, "blob-*"))
		flip(t, bs[0], otHeaderSize+otBlobRecHdr+100)
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		bad := 0
		for k := range m {
			_, _, err := s.Get("b", k)
			if errors.Is(err, errOTCorrupt) {
				bad++
			}
		}
		if _, _, err := s.Verify(); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("blob damage not detected by verify (current-version reads failing: %d): %v", bad, err)
		}
		if _, err := s.Compact(otRetention{}); err == nil {
			// compaction may keep the damaged blob in place (it is above the live threshold), but
			// it must never copy damaged bytes as good: the store still reports the damage.
			if _, _, err := s.Verify(); !errors.Is(err, errOTCorrupt) {
				t.Fatalf("damage lost by compaction: %v", err)
			}
		}
	})
	t.Run("manifest", func(t *testing.T) {
		dir, opt, _ := build(t)
		ms, _ := filepath.Glob(filepath.Join(dir, "MANIFEST-*"))
		flip(t, ms[0], 20)
		if _, err := otOpen(dir, opt); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("open: %v", err)
		}
	})
	t.Run("current-missing", func(t *testing.T) {
		dir, opt, _ := build(t)
		os.Remove(filepath.Join(dir, "CURRENT"))
		if _, err := otOpen(dir, opt); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("open without CURRENT: %v", err)
		}
		if ents, _ := os.ReadDir(dir); len(ents) < 3 {
			t.Fatal("store files were deleted")
		}
	})
	t.Run("wal", func(t *testing.T) {
		mk := func(t *testing.T) (string, otOptions, string) {
			dir := t.TempDir()
			opt := otTestOpts()
			opt.MemFlush = 1 << 30
			s, _ := otOpen(dir, opt)
			s.CreateBucket("b")
			for i := range 10 {
				s.Put("b", fmt.Sprint("w", i), bytes.Repeat([]byte{byte(i)}, 100), "", nil)
			}
			s.Abandon()
			ws, _ := filepath.Glob(filepath.Join(dir, "wal-*"))
			return dir, opt, ws[0]
		}
		// torn tail: the last record is cut; earlier records survive
		dir, opt, w := mk(t)
		st, _ := os.Stat(w)
		os.Truncate(w, st.Size()-30)
		s, err := otOpen(dir, opt)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.Get("b", "w8"); err != nil {
			t.Fatalf("w8 lost: %v", err)
		}
		if _, _, err := s.Get("b", "w9"); !errors.Is(err, errOTNotFound) {
			t.Fatalf("torn w9: %v", err)
		}
		s.Close()
		// damage in the middle with valid records after it: refuse
		dir, opt, w = mk(t)
		flip(t, w, 200)
		if _, err := otOpen(dir, opt); !errors.Is(err, errOTCorrupt) {
			t.Fatalf("mid-log damage: %v", err)
		}
	})
}
