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

func TestBacklogNativeLZ4FrameView1882(t *testing.T) {
	root := "/tmp/zs-resume/studies/1881"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name               string
		N                  int
		PlainSHA, FrameSHA string
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	var stream, expected []byte
	fns := []func([]byte, hcLz4z3Limits) ([]byte, []byte, hcLz4z3FrameStats, error){stockLZ4AnalyzeFrames1882, hcLz4z3AnalyzeFrames}
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(root, "data", r.Name+".lz4"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.FrameSHA {
			t.Fatal("external frame identity")
		}
		p, q, st, e := fns[0](b, hcLz4z3Limits{})
		if e != nil || len(p) != r.N || fmt.Sprintf("%x", sha256.Sum256(p)) != r.PlainSHA {
			t.Fatalf("stock identity %v", e)
		}
		stream = append(stream, b...)
		expected = append(expected, p...)
		for pair := 0; pair < 2; pair++ {
			for j := 0; j < 2; j++ {
				i := (j + pair) % 2
				runtime.GC()
				var m, n runtime.MemStats
				runtime.ReadMemStats(&m)
				start := time.Now()
				got, recipe, s, e := fns[i](b, hcLz4z3Limits{})
				elapsed := time.Since(start)
				runtime.ReadMemStats(&n)
				if e != nil || !bytes.Equal(got, p) || !bytes.Equal(recipe, q) || !reflect.DeepEqual(s, st) {
					t.Fatalf("%s stock frame/recipe/stats mismatch %v", r.Name, e)
				}
				h := sha256.New()
				if e = hcLz4z3ReplayFrames(h, recipe, bytes.NewReader(got), hcLz4z3Limits{}); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != r.FrameSHA {
					t.Fatalf("published frame replay %v", e)
				}
				t.Logf("%s pair=%d arm=%d CPU-wall=%s alloc=%d", r.Name, pair, i, elapsed, n.TotalAlloc-m.TotalAlloc)
			}
		}
		for _, fn := range fns {
			if _, _, _, e = fn(b, hcLz4z3Limits{MaxDecoded: r.N - 1}); e == nil {
				t.Fatal("accepted beyond original frame cap")
			}
			if _, _, _, e = fn(b[:len(b)-1], hcLz4z3Limits{}); e == nil {
				t.Fatal("truncated frame accepted")
			}
		}
	}
	stream = append(stream, []byte("literal tail")...)
	p, q, st, e := fns[0](stream, hcLz4z3Limits{})
	if e != nil || !bytes.Equal(p, expected) {
		t.Fatalf("combined stock identity %v", e)
	}
	p2, q2, st2, e := fns[1](stream, hcLz4z3Limits{})
	if e != nil || !bytes.Equal(p2, p) || !bytes.Equal(q2, q) || !reflect.DeepEqual(st2, st) {
		t.Fatalf("combined exact %v", e)
	}
	h := sha256.New()
	if e = hcLz4z3ReplayFrames(h, q2, bytes.NewReader(p2), hcLz4z3Limits{}); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", sha256.Sum256(stream)) {
		t.Fatalf("combined replay %v", e)
	}
}
