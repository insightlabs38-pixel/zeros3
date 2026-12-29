package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"unsafe"
)

type counted3819 struct {
	r            *bytes.Reader
	bytes, calls int64
}

func (r *counted3819) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.bytes += int64(n)
	r.calls++
	return n, e
}
func TestBacklogNativeXZPagedPlan3819(t *testing.T) {
	var rows []struct {
		Name, Path string
		Wire, Raw  int64
		Many       int
		WireSHA    string `json:"wire_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3818/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		t.Run(x.Name, func(t *testing.T) {
			wire, e := os.ReadFile(x.Path)
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != x.WireSHA {
				t.Fatal("actual wire")
			}
			ctx := context.Background()
			a := &counted3819{r: bytes.NewReader(wire)}
			z := &counted3819{r: bytes.NewReader(wire)}
			p, e := planXZStreams(ctx, a, x.Wire, x.Raw, 4<<20, 70000)
			if e != nil {
				t.Fatal(e)
			}
			small, groups, e := planXZStreamBatches(ctx, z, x.Wire, x.Raw, 4<<20, 70000)
			if e != nil {
				t.Fatal(e)
			}
			if len(p) <= 1024 && (len(groups) != 0 || len(small) != len(p)) {
				t.Fatal("small plan")
			}
			if len(p) > 1024 && (len(groups) == 0 || len(small) != 0) {
				t.Fatal("large grouped plan")
			}
			seen := 0
			e = visitXZStreamBatches(ctx, z, small, groups, 4<<20, func(q XZStreamExtent) error {
				if seen >= len(p) || q != p[seen] {
					return fmt.Errorf("member %d differs", seen)
				}
				seen++
				return nil
			})
			if e != nil || seen != len(p) {
				t.Fatal(seen, len(p), e)
			}
			if x.Many > 0 && seen != x.Many {
				t.Fatal("actual member count")
			}
			if seen <= 1024 && (a.bytes != z.bytes || a.calls != z.calls) {
				t.Fatal("small extra input", a.bytes, z.bytes, a.calls, z.calls)
			}
			if seen > 1024 && uintptr(cap(groups))*unsafe.Sizeof(xzStreamGroup{}) > uintptr(cap(p))*unsafe.Sizeof(XZStreamExtent{})/16 {
				t.Fatal("group retained descriptors")
			}
			if _, _, e = planXZStreamBatches(ctx, bytes.NewReader(wire), x.Wire, x.Raw+1, 4<<20, 70000); e == nil {
				t.Fatal("wrong output")
			}
			if seen > 1 {
				if _, _, e = planXZStreamBatches(ctx, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, seen-1); e == nil {
					t.Fatal("member budget")
				}
			}
			canceled, cancel := context.WithCancel(ctx)
			cancel()
			if _, _, e = planXZStreamBatches(canceled, bytes.NewReader(wire), x.Wire, x.Raw, 4<<20, 70000); e == nil {
				t.Fatal("cancel")
			}
			t.Logf("actual members=%d stockLogical=%d/%d groupedLogical=%d/%d stock descriptor allocated=%d retained small=%d groups=%d", seen, a.bytes, a.calls, z.bytes, z.calls, uintptr(cap(p))*unsafe.Sizeof(XZStreamExtent{}), uintptr(cap(small))*unsafe.Sizeof(XZStreamExtent{}), uintptr(cap(groups))*unsafe.Sizeof(xzStreamGroup{}))
		})
	}
}
