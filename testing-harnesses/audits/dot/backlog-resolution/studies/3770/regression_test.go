package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogJournalTailStream3770(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	store, e := OpenStore(root)
	must(e)
	must(store.CreateBucket("actual"))
	for i := 0; i < 8; i++ {
		_, e = store.PutObject("actual", fmt.Sprintf("obj-%d", i), src[i*8192:(i+1)*8192], "application/octet-stream", nil)
		must(e)
	}
	must(store.Close())
	original, e := os.ReadFile(filepath.Join(root, "journal", "visibility.log"))
	must(e)
	if len(original) == 0 {
		t.Fatal("empty actual journal")
	}
	type arm struct {
		size       int64
		sparse     bool
		zeroOnly   bool
		fragmented bool
	}
	for _, x := range []arm{{0, false, false, false}, {1, false, false, false}, {4097, false, false, false}, {(1 << 20) + 17, false, false, false}, {(32 << 20) + 13, true, false, false}, {(32 << 20) + 13, true, true, false}, {(32 << 20) + 13, true, false, true}} {
		var vals [2]uint64
		var allocated [2]int64
		var times [2]time.Duration
		var refSHA string
		for k := 0; k < 2; k++ {
			target := filepath.Join(t.TempDir(), "store")
			must(os.CopyFS(target, os.DirFS(root)))
			path := filepath.Join(target, "journal", "visibility.log")
			f, e := os.OpenFile(path, os.O_RDWR, 0)
			must(e)
			off := int64(len(original))
			if x.sparse {
				must(f.Truncate(off + x.size))
				if x.size > 0 && !x.zeroOnly {
					_, e = f.WriteAt(src[:min(int64(len(src)), 8192)], off+17)
					must(e)
					_, e = f.WriteAt(src[8192:8192+257], off+x.size-257)
					must(e)
					if x.fragmented {
						for at := int64(1 << 20); at < x.size-257; at += 1 << 20 {
							_, e = f.WriteAt(src[9000:10000], off+at+37)
							must(e)
						}
					}
				}
			} else {
				for at := int64(0); at < x.size; {
					n := min(x.size-at, int64(len(src)))
					_, e = f.WriteAt(src[:n], off+at)
					must(e)
					at += n
				}
			}
			must(f.Sync())
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, off, x.size))
			must(e)
			if n != x.size {
				t.Fatal("fixture")
			}
			want := hex.EncodeToString(h.Sum(nil))
			if k == 0 {
				refSHA = want
			} else if want != refSHA {
				t.Fatal("fixture mismatch")
			}
			d := &journalDamage{Offset: off, Size: off + x.size, Cause: journalCauseShortFrame, Incomplete: true, Detail: "owned recovery-copy fixture", LaterValid: -1, CorrectLen: -1}
			v := tailVerdict{Discard: true, Proof: "isolated copy-boundary fixture"}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var rec *tailRecovery
			if k == 0 {
				rec, e = discardJournalTailStock3770(f, path, d, v)
			} else {
				rec, e = discardJournalTail(f, path, d, v)
			}
			times[k] = time.Since(start)
			runtime.ReadMemStats(&b)
			vals[k] = b.TotalAlloc - a.TotalAlloc
			must(e)
			must(f.Close())
			if rec.SHA256 != want || rec.Bytes != x.size || rec.Offset != off || rec.Proof != v.Proof {
				t.Fatal("receipt", rec)
			}
			out, e := os.Open(filepath.Join(rec.Quarantine, "tail.bin"))
			must(e)
			stat, e := out.Stat()
			must(e)
			allocated[k] = stat.Sys().(*syscall.Stat_t).Blocks * 512
			if stat.Size() != x.size {
				t.Fatal("logical sparse size")
			}
			n, e = io.Copy(hReset3770(h), out)
			must(e)
			must(out.Close())
			if n != x.size || hex.EncodeToString(h.Sum(nil)) != want {
				t.Fatal("exact quarantined bytes")
			}
			bjson, e := os.ReadFile(filepath.Join(rec.Quarantine, "record.json"))
			must(e)
			var saved tailRecovery
			must(json.Unmarshal(bjson, &saved))
			if saved.SHA256 != want || saved.Bytes != x.size || saved.Offset != off {
				t.Fatal("durable receipt")
			}
			got, e := os.ReadFile(path)
			must(e)
			if !bytes.Equal(got, original) {
				t.Fatal("native prefix changed")
			}
			s, e := OpenStore(target)
			must(e)
			for i := 0; i < 8; i++ {
				_, body, e := s.GetObject("actual", fmt.Sprintf("obj-%d", i))
				must(e)
				if !bytes.Equal(body, src[i*8192:(i+1)*8192]) {
					t.Fatal("reopen body", i)
				}
			}
			r, e := s.Verify(true)
			must(e)
			if !r.OK() {
				t.Fatal(r.Issues)
			}
			must(s.Close())
		}
		if x.size >= 32<<20 && vals[1] > 1<<20 {
			t.Fatal("bounded staging allocation", vals)
		}
		if x.sparse && allocated[1] >= allocated[0]/8 {
			t.Fatal("actual sparse allocated reduction", allocated)
		}
		t.Logf("actual native prefix=%d tail=%d sparse=%t zeroOnly=%t fragmented=%t allocation=%v allocatedDisk=%v wall=%v exact durable receipt/reopen", len(original), x.size, x.sparse, x.zeroOnly, x.fragmented, vals, allocated, times)
	}
	for _, mode := range []string{"fault-before-truncate", "short-source"} {
		path := filepath.Join(t.TempDir(), "visibility.log")
		f, e := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
		must(e)
		raw := append(bytes.Clone(original), src[:8193]...)
		_, e = f.Write(raw)
		must(e)
		must(f.Sync())
		offset := int64(len(original))
		d := &journalDamage{Offset: offset, Size: int64(len(raw)), Cause: journalCauseShortFrame}
		v := tailVerdict{Discard: true, Proof: "owned boundary"}
		injected := errors.New("fixture fault")
		if mode == "fault-before-truncate" {
			testJournalFault = func(p string, n int) (int, error) {
				if p == faultTailDiscard {
					return 0, injected
				}
				return n, nil
			}
		} else {
			d.Size++
		}
		_, e = discardJournalTail(f, path, d, v)
		testJournalFault = nil
		must(f.Close())
		if e == nil || mode == "fault-before-truncate" && !errors.Is(e, injected) {
			t.Fatal("expected fail", mode, e)
		}
		after, e := os.ReadFile(path)
		must(e)
		if !bytes.Equal(after, raw) {
			t.Fatal("changed original after failed quarantine", mode)
		}
		qs, e := filepath.Glob(filepath.Join(filepath.Dir(path), "quarantine", "tail-*", "record.json"))
		must(e)
		if mode == "fault-before-truncate" {
			if len(qs) != 1 {
				t.Fatal("missing durable receipt", qs)
			}
			tail, e := os.ReadFile(filepath.Join(filepath.Dir(qs[0]), "tail.bin"))
			must(e)
			if !bytes.Equal(tail, src[:8193]) {
				t.Fatal("fault durable tail")
			}
		} else if len(qs) != 0 {
			t.Fatal("short source published receipt")
		}
	}
}
func hReset3770(h interface {
	Reset()
	Write([]byte) (int, error)
}) io.Writer { h.Reset(); return h }
