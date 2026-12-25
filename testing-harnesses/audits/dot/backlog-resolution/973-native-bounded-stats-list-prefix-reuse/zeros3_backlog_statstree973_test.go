package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type statRepeat973 struct {
	b   []byte
	off int
}

func (r *statRepeat973) Read(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		k := copy(p, r.b[r.off:])
		n += k
		p = p[k:]
		r.off = (r.off + k) % len(r.b)
	}
	return n, nil
}
func statCPU973() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogStatsTree973(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_973_ROOT")
	dir := os.Getenv("ZEROS3_973_STORE")
	receipt := os.Getenv("ZEROS3_973_RECEIPT")
	if w == "" || dir == "" || receipt == "" {
		t.Fatal("explicit scratch paths required")
	}
	mode := os.Getenv("ZEROS3_973_MODE")
	if mode == "setup" {
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		s.setRepMode(repModeOff)
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		for _, family := range []string{"A", "B"} {
			raw, e := os.ReadFile(filepath.Join(w, "ext94", "tree"+family, "bin/zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			for variant := 0; variant < 2; variant++ {
				src := raw
				if variant != 0 {
					src = bytes.Clone(raw)
					for j := 0; j < 256; j++ {
						src[(j*7919)%len(src)] ^= 1
					}
				}
				const size int64 = 132 << 20
				h := sha256.New()
				if _, e = io.Copy(h, io.LimitReader(&statRepeat973{b: src}, size)); e != nil {
					t.Fatal(e)
				}
				key := fmt.Sprintf("source/%s/%d", family, variant)
				done := s.beginOp()
				ing, e := s.ingestStream(io.LimitReader(&statRepeat973{b: src}, size), true, ingestOptions{size: size, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", key)
				if e != nil || m.list == nil || m.man.ObjectSHA256 != fmt.Sprintf("%x", h.Sum(nil)) {
					t.Fatal("native exact source", key, e)
				}
				// A high-reuse cohort and ordinary unique-source scopes in one exact store.
				copies := 48
				if os.Getenv("ZEROS3_973_LOW_REUSE") != "" {
					copies = 0
				}
				for j := 0; j < copies; j++ {
					dst := fmt.Sprintf("%s/%s/%d/%02d", []string{"inside", "outside"}[j%2], family, variant, j)
					if _, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: key, DstBucket: "b", DstKey: dst}); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		// Non-paged references are an ordinary control included in the same scope
		// and can also be measured separately via prefix.
		small := 512
		if os.Getenv("ZEROS3_973_LOW_REUSE") != "" {
			small = 4096
		}
		for i := 0; i < small; i++ {
			body := []byte(fmt.Sprintf("ordinary/%06d", i))
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", fmt.Sprintf("small/%06d", i), ing, "", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		vr, e := s.Verify(false)
		if e != nil || !vr.OK() {
			t.Fatal("exact native healthy store", e, vr.Issues)
		}
		t.Log("created persistent test-only scratch fixture")
		return
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	scopes := []statsScope{{}, {bucket: "b", prefix: "inside/"}, {bucket: "b", key: "source/A/0"}, {bucket: "b", prefix: "small/"}}
	var wanted []StatsResult
	if mode == "compare" {
		b, e := os.ReadFile(receipt)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &wanted); e != nil {
			t.Fatal(e)
		}
		if len(wanted) != len(scopes) {
			t.Fatal("receipt count")
		}
	}
	var got []StatsResult
	for i, sel := range scopes {
		var prior StatsResult
		trials := 6
		if os.Getenv("ZEROS3_973_RACE") != "" {
			trials = 2
		}
		for trial := 0; trial < trials; trial++ {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, at := statCPU973(), time.Now()
			r, e := s.computeStats(sel)
			wall, cpu := time.Since(at), statCPU973()-cpu
			runtime.ReadMemStats(&b)
			if e != nil {
				t.Fatal(e)
			}
			if trial == 0 {
				prior = r
				got = append(got, r)
			} else if !reflect.DeepEqual(r, prior) {
				t.Fatal("repeat full stats result changed", i, trial)
			}
			if mode == "compare" && !reflect.DeepEqual(r, wanted[i]) {
				t.Fatalf("same-source exact stats mismatch scope=%d candidate=%+v baseline=%+v", i, r, wanted[i])
			}
			t.Logf("stat973 mode=%s scope=%d trial=%d roots=%d refs=%d logical=%d cpu_ns=%d wall=%s alloc=%d", mode, i, trial, r.CurrentObjectCount, r.LogicalChunkReferenceCount, r.LogicalCurrentBytes, cpu, wall, b.TotalAlloc-a.TotalAlloc)
		}
	}
	if mode == "record" {
		b, e := json.Marshal(got)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(receipt, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	vr, e := s.Verify(false)
	if e != nil || !vr.OK() {
		t.Fatal("native healthy exact post stats", e, vr.Issues)
	}
}
