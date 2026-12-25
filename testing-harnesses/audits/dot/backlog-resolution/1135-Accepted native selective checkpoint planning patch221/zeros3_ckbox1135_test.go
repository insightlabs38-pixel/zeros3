package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogCKBox1135(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1135_ROOT")
	for _, input := range []struct{ name, sha string }{{"base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(input.name, func(t *testing.T) {
			p := filepath.Join(root, "ckshard700-native", input.name)
			raw, e := os.ReadFile(p)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != input.sha {
				t.Fatal("source identity", e)
			}
			ts := woven677Load(t, p)
			for _, extended := range []bool{false, true} {
				t.Run(fmt.Sprint("extended=", extended), func(t *testing.T) {
					host := t.TempDir()
					tensors := ts
					if extended {
						tensors = append([]woven677Tensor(nil), ts...)
						for n := 0; n < 512; n++ {
							x := ts[n%len(ts)]
							x.name = fmt.Sprintf("derived.%04d", n)
							const r, c = 16, 64
							off := (n % (x.rows - r + 1)) * x.cols * 2
							b := make([]byte, 0, r*c*2)
							for i := 0; i < r; i++ {
								at := off + i*x.cols*2
								b = append(b, x.data[at:at+c*2]...)
							}
							x.rows, x.cols, x.data = r, c, b
							tensors = append(tensors, x)
						}
					}
					woven677Write(t, filepath.Join(host, "one"), tensors, 4)
					woven677Write(t, filepath.Join(host, "two"), ts, 4)
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					a, e := s.CheckpointSave(host, "", 0, nil, false, false)
					if e != nil {
						t.Fatal(e)
					}
					r, e := s.CheckpointOpen(a.Root.Tree, a.Root.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer r.Close()
					if e = r.r.Check(); e != nil {
						t.Fatal(e)
					}
					all := r.Tensors()
					var wide []CheckpointBox
					for i, x := range all {
						if x.Dir == "one" {
							wide = append(wide, CheckpointBox{Name: x.Name, Dir: x.Dir, As: fmt.Sprintf("out-%d", i)})
						}
					}
					sel := CheckpointBox{Name: ts[0].name, Dir: "one", From: []int64{1, 2}, To: []int64{8, 16}}
					requests := [][]CheckpointBox{nil, {sel}, {sel, {Name: ts[1].name, Dir: "two", As: "two"}}, wide, {{Name: ts[0].name}}, {{Name: "nonexistent"}}, {{Name: ts[0].name, Dir: "one", Format: "not-a-format"}}, {{Name: ts[0].name, Dir: "one", From: []int64{1}, To: []int64{2}}}}
					for i, req := range requests {
						got, ge := r.Boxes(req)
						want, we := r.boxes1135Stock(req)
						if fmt.Sprint(ge) != fmt.Sprint(we) || !reflect.DeepEqual(got, want) {
							t.Fatalf("plan mismatch %d %v %v", i, ge, we)
						}
						if ge == nil && len(got) > 0 {
							var x, y bytes.Buffer
							if e = r.WriteSafetensors(&x, got, nil); e != nil {
								t.Fatal(e)
							}
							if e = r.WriteSafetensors(&y, want, nil); e != nil || !bytes.Equal(x.Bytes(), y.Bytes()) {
								t.Fatal("serialized mismatch", e)
							}
						}
					}
					for _, q := range []struct {
						name string
						req  []CheckpointBox
						reps int
					}{{"one", requests[1], 25}, {"two", requests[2], 25}, {"all", wide, 3}} {
						for round := 0; round < 4; round++ {
							for arm := 0; arm < 2; arm++ {
								candidate := (round+arm)%2 == 1
								fn := r.boxes1135Stock
								if candidate {
									fn = r.Boxes
								}
								runtime.GC()
								var before, after runtime.MemStats
								runtime.ReadMemStats(&before)
								start := time.Now()
								for i := 0; i < q.reps; i++ {
									if _, e = fn(q.req); e != nil {
										t.Fatal(e)
									}
								}
								elapsed := time.Since(start)
								runtime.ReadMemStats(&after)
								t.Logf("ckbox1135 extended=%t tensors=%d query=%s candidate=%t round=%d reps=%d alloc=%d ns=%d", extended, len(all), q.name, candidate, round, q.reps, after.TotalAlloc-before.TotalAlloc, elapsed.Nanoseconds())
							}
						}
					}
				})
			}
		})
	}
}
