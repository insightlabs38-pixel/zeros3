//go:build df270lab

package main

// DF270 lab: what changing documents costs. DF270_DATA has directories of successive revisions of one document (gh: GitHub's API
// description from the releases of @octokit/openapi; bcd: @mdn/browser-compat-data), made by code/fetch.py. Arms, each in a store of its own:
//
//	full, full2  the document as an ordinary value, written whole each time (content-defined chunks of 64 KiB; full2 is the A/A)
//	doc          this section: structured
//	log          patches beside an ordinary value, read by applying them, folded when there are 32 (an overlay, of this lab alone)
//
// go test -tags df270lab -run TestDF270Lab/NAME -v

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type df270Arm struct {
	name, dir, id string
	s             *Store
	cur           []byte
	pend          []json.RawMessage
	took          []time.Duration
	wrote, meta   []int64
	read, gets    []time.Duration
	whole         []time.Duration
}

func df270Arms(t *testing.T, doc []byte, names ...string) (l []*df270Arm) {
	for _, n := range names {
		a := &df270Arm{name: n, dir: t.TempDir()}
		a.s = b4OpenMaint(t, a.dir)
		a.id = must2(a.s.RecordsCreate("")).ID
		a.put(doc)
		a.took, a.wrote, a.meta = nil, nil, nil
		l = append(l, a)
	}
	return l
}

func (a *df270Arm) doc() bool { return a.name[:3] == "doc" }

// use sets the sizes of an arm: doc, or doc-BYTES-SEGMENTS.
func (a *df270Arm) use() {
	sdSegment, sdGroup, sdDirect = 4<<10, 32, 7
	if _, err := fmt.Sscanf(a.name, "doc-%d-%d", &sdSegment, &sdGroup); err == nil {
		sdSegment, sdDirect = sdSegment<<10, sdGroup/4-1
	}
}

func (a *df270Arm) put(doc []byte) {
	a.use()
	t0 := time.Now()
	var res *RecordBatchResult
	if a.doc() {
		res = must2(a.s.JSONCommit(labCtx, a.id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Put: doc}}})).RecordBatchResult
	} else {
		b := RecordBatch{Ops: []RecordOp{{Op: "put", Key: "d", Value: must2(sdCanonical(doc))}}}
		for i := range a.pend {
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: fmt.Sprintf("d\x00%04d", i)})
		}
		a.pend = nil
		res = must2(a.s.RecordsCommit(a.id, &b))
	}
	a.did(t0, res)
}

func (a *df270Arm) did(t0 time.Time, res *RecordBatchResult) {
	a.took = append(a.took, time.Since(t0))
	a.wrote, a.meta = append(a.wrote, res.ChunkBytes+res.NodeBytes), append(a.meta, res.NodeBytes)
}

// patch: full reads the value, applies the patch to it in memory as one piece, and writes it.
func (a *df270Arm) patch(p []byte) {
	a.use()
	t0 := time.Now()
	switch {
	case a.doc():
		a.did(t0, must2(a.s.JSONCommit(labCtx, a.id, &JSONBatch{Docs: []JSONEdit{{Key: "d", Patch: p}}})).RecordBatchResult)
	case a.name == "log":
		if len(a.pend) < 32 {
			a.did(t0, must2(a.s.RecordsCommit(a.id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: fmt.Sprintf("d\x00%04d", len(a.pend)), Value: p}}})))
			a.pend = append(a.pend, p)
			return
		}
		a.pend = append(a.pend, p)
		b := a.now(nil)
		ops := []RecordOp{{Op: "put", Key: "d", Value: b}}
		for i := range 32 {
			ops = append(ops, RecordOp{Op: "delete", Key: fmt.Sprintf("d\x00%04d", i)})
		}
		a.pend = nil
		a.did(t0, must2(a.s.RecordsCommit(a.id, &RecordBatch{Ops: ops})))
	default:
		b := a.now(p)
		a.did(t0, must2(a.s.RecordsCommit(a.id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "d", Value: b}}})))
	}
}

// now is the document with the pending patches and p.
func (a *df270Arm) now(p []byte) []byte {
	rd := must2(a.s.RecordsOpen(a.id, 0))
	defer rd.Close()
	b, _, err := rd.Get("d")
	if err != nil {
		panic(err)
	}
	l := a.pend
	if p != nil {
		l = append(slices.Clone(l), p)
	}
	if len(l) == 0 {
		return b
	}
	d := sdText(b)
	for _, x := range l {
		for _, o := range must2(sdOps(x)) {
			if err := d.do(&o, recMaxValue); err != nil {
				panic(err)
			}
		}
	}
	return d.text(sdAt{}, sdAt{len(d.p), 0})
}

func (a *df270Arm) get(path string) []byte {
	a.use()
	t0 := time.Now()
	var v []byte
	if a.doc() {
		rd := must2(a.s.RecordsOpen(a.id, 0))
		v = must2(rd.JSONGet("d", path)).Value
		rd.Close()
	} else {
		v = must2(sdText(a.now(nil)).get(path))
	}
	a.gets = append(a.gets, time.Since(t0))
	return v
}

func (a *df270Arm) all() []byte {
	a.use()
	t0 := time.Now()
	b := a.now(nil)
	a.whole = append(a.whole, time.Since(t0))
	return b
}

var labCtx = context.Background()

func df270Pct[T int64 | time.Duration](x []T, p int) T {
	if len(x) == 0 {
		return 0
	}
	x = slices.Clone(x)
	slices.Sort(x)
	return x[min(len(x)-1, len(x)*p/100)]
}

func df270Report(t *testing.T, arms []*df270Arm, settle bool) {
	t.Logf("%-9s %9s %9s %10s %10s %10s %9s %9s %9s %11s %11s %11s", "arm", "edit p50", "p95", "wrote p50", "p95", "of it meta", "path p50", "p95", "whole", "disk", "settled", "head only")
	for _, a := range arms {
		us := func(d time.Duration) string { return fmt.Sprint(d.Round(time.Microsecond)) }
		line := fmt.Sprintf("%-9s %9s %9s %10d %10d %10d %9s %9s %9s %11d", a.name, us(df270Pct(a.took, 50)), us(df270Pct(a.took, 95)), df270Pct(a.wrote, 50), df270Pct(a.wrote, 95), df270Pct(a.meta, 50),
			us(df270Pct(a.gets, 50)), us(df270Pct(a.gets, 95)), us(df270Pct(a.whole, 50)), df270Disk(a.dir))
		if settle {
			for _, head := range []bool{false, true} {
				if head {
					must2(a.s.RecordsRetain(a.id, 1))
				}
				mustOK(t, a.s.Close())
				must2(gcCollect(a.dir, true))
				must2(repackStore(a.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}))
				line += fmt.Sprintf(" %11d", df270Disk(a.dir))
				a.s = b4OpenMaint(t, a.dir)
			}
		}
		t.Log(line)
		a.s.Close()
	}
}

func df270Disk(dir string) (n int64) {
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err == nil && i.Mode().IsRegular() {
			n += i.Size()
		}
		return nil
	})
	return n
}

func df270Revisions(t *testing.T, set string, most int) (l [][]byte) {
	fs, _ := filepath.Glob(filepath.Join(os.Getenv("DF270_DATA"), set, "*.json"))
	if len(fs) == 0 {
		t.Skip("no DF270_DATA")
	}
	for _, f := range fs[:min(len(fs), most)] {
		c := sdCanon{in: must2(os.ReadFile(f)), last: true}
		mustOK(t, c.whole())
		if len(l) == 0 || !bytes.Equal(l[len(l)-1], c.out) {
			l = append(l, c.out)
		}
	}
	return l
}

func TestDF270Lab(t *testing.T) {
	for _, set := range []string{"gh", "bcd"} {
		t.Run("revisions-"+set, func(t *testing.T) {
			l := df270Revisions(t, set, 26)
			arms := df270Arms(t, l[0], "full", "doc", "full2")
			patched := df270Arms(t, l[0], "doc")[0]
			patched.name = "doc"
			var size []int64
			for i, d := range l[1:] {
				p := sdPatchJSON(sdDiff(nil, "", l[i], d))
				size = append(size, int64(len(p)))
				for k := range arms {
					arms[(i+k)%len(arms)].put(d)
				}
				patched.patch(p)
				for _, a := range append(arms, patched) {
					if i%8 == 0 && !bytes.Equal(a.all(), d) {
						t.Fatalf("%s: revision %d", a.name, i)
					}
				}
			}
			t.Logf("== %s: %d revisions, the last of %d bytes, put whole; the last line: as patches (p50 %d bytes, p95 %d)", set, len(l), len(l[len(l)-1]), df270Pct(size, 50), df270Pct(size, 95))
			if out := os.Getenv("DF270_OUT"); out != "" { // for code/export_read.py
				for _, a := range []*df270Arm{arms[1], patched} {
					f := must2(os.Create(filepath.Join(out, fmt.Sprintf("%s-%d.zrx", set, b2i(a == patched)))))
					must2(a.s.RecordsExport(f, a.id, 0, 0))
					mustOK(t, f.Close())
				}
			}
			df270Report(t, append(arms, patched), true)
		})
	}
	for _, n := range []int{8 << 10, 100 << 10, 1 << 20, 12 << 20} {
		t.Run(fmt.Sprintf("edits-%d", n>>10), func(t *testing.T) {
			whole := df270Revisions(t, "bcd", 1)[0]
			doc := whole
			if n < 12<<20 { // as many members of its api as make this size
				out := []byte(`{"api":{`)
				sdEach(must2(sdText(whole).get("/api")), func(k, v []byte) error {
					if len(out)+len(v) < n {
						if out[len(out)-1] != '{' {
							out = append(out, ',')
						}
						out = append(append(append(out, k...), ':'), v...)
					}
					return nil
				})
				doc = append(out, "}}"...)
			}
			var paths []string
			r := rand.New(rand.NewPCG(270, uint64(n)))
			var walk func(p string, v []byte)
			walk = func(p string, v []byte) {
				if v[0] != '{' && v[0] != '[' {
					if r.IntN(1+len(doc)/20000) == 0 {
						paths = append(paths, p)
					}
					return
				}
				i := 0
				sdEach(v, func(k, v []byte) error {
					if k != nil {
						walk(p+"/"+sdStep(sdUnquote(k)), v)
					} else {
						walk(fmt.Sprintf("%s/%d", p, i), v)
					}
					i++
					return nil
				})
			}
			walk("", doc)
			names := strings.Fields(cmp.Or(os.Getenv("DF270_ARMS"), "full doc log full2"))
			arms := df270Arms(t, doc, names...)
			edits := 200
			if n >= 12<<20 {
				edits = 60
			}
			for i := range edits {
				path := paths[r.IntN(len(paths))]
				var p string
				switch i % 3 {
				case 0:
					p = fmt.Sprintf(`[{"op":"replace","path":%s,"value":"edit %d"}]`, must2(json.Marshal(path)), i)
				case 1:
					p = fmt.Sprintf(`[{"op":"add","path":%s,"value":{"added":%d,"by":"edit"}}]`, must2(json.Marshal(filepath.Dir(path)+fmt.Sprintf("/zz%d", i))), i)
					if c := path[len(path)-1]; c >= '0' && c <= '9' {
						p = fmt.Sprintf(`[{"op":"replace","path":%s,"value":%d}]`, must2(json.Marshal(path)), i)
					}
				default:
					p = fmt.Sprintf(`[{"op":"test","path":%s,"value":%s},{"op":"replace","path":%s,"value":[%d,null]}]`, must2(json.Marshal(path)), arms[0].get(path), must2(json.Marshal(path)), i)
				}
				if i%3 == 2 { // it is an array now
					paths = slices.DeleteFunc(paths, func(x string) bool { return x == path })
				}
				for k := range arms {
					arms[(i+k)%len(arms)].patch([]byte(p))
				}
				at := paths[r.IntN(len(paths))]
				var want []byte
				for k := range arms {
					v := arms[(i+k)%len(arms)].get(at)
					if want != nil && !bytes.Equal(v, want) {
						t.Fatal("arms differ")
					}
					want = v
				}
				if i%20 == 19 {
					want = nil
					for k := range arms {
						v := arms[(i+k)%len(arms)].all()
						if want != nil && !bytes.Equal(v, want) {
							t.Fatal("arms differ")
						}
						want = v
					}
				}
			}
			arms[0].gets = arms[0].gets[edits/3:]
			t.Logf("== %d single edits of a document of %d bytes", edits, len(doc))
			df270Report(t, arms, true)
		})
	}
	t.Run("index", func(t *testing.T) { // an index by three fields of 24 documents of 1 MB, and an edit of one of them each time
		whole := sdItems(must2(sdText(df270Revisions(t, "bcd", 1)[0]).get("/api")))
		for _, name := range []string{"full", "doc", "full", "doc"} {
			a := &df270Arm{name: name, dir: t.TempDir()}
			a.use()
			a.s = b4OpenMaint(t, a.dir)
			a.id = must2(a.s.RecordsCreate("")).ID
			for i := range 24 {
				b := fmt.Appendf(nil, `{"info":{"name":"n%d","rank":%d},"api":{`, i, i)
				for k, x := range whole[i*10:] {
					if len(b) > 1<<20 {
						break
					}
					if k > 0 {
						b = append(b, ',')
					}
					b = append(append(append(b, x.key...), ':'), x.val...)
				}
				b = append(b, "}}"...)
				if name == "doc" {
					must2(a.s.JSONCommit(labCtx, a.id, &JSONBatch{Docs: []JSONEdit{{Key: fmt.Sprint(i), Put: b}}}))
				} else {
					must2(a.s.RecordsCommit(a.id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: fmt.Sprint(i), Value: must2(sdCanonical(b))}}}))
				}
			}
			t0 := time.Now()
			ix := must2(a.s.IndexCreate(IndexDef{Source: a.id, Format: "json", Fields: []IndexField{{Path: "/info/name", Type: "text"}}, Include: []IndexField{{Path: "/info/rank", Type: "int"}}}, IndexRefreshOptions{})).Root.ID
			made := time.Since(t0)
			var took, one []time.Duration
			for i := range 60 {
				p := json.RawMessage(fmt.Sprintf(`[{"op":"set","path":"/info/rank","value":%d},{"op":"set","path":"/api/zz%d","value":{"a":[1,2,3]}}]`, 100+i, i))
				k := fmt.Sprint(i % 24)
				if name == "doc" {
					must2(a.s.JSONCommit(labCtx, a.id, &JSONBatch{Docs: []JSONEdit{{Key: k, Patch: p}}}))
				} else {
					rd := must2(a.s.RecordsOpen(a.id, 0))
					v, _, err := rd.Get(k)
					mustOK(t, err)
					rd.Close()
					d := sdText(v)
					for _, o := range must2(sdOps(p)) {
						mustOK(t, d.do(&o, recMaxValue))
					}
					must2(a.s.RecordsCommit(a.id, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: k, Value: d.text(sdAt{}, sdAt{len(d.p), 0})}}}))
				}
				t0 = time.Now()
				must2(a.s.IndexRefresh(ix, IndexRefreshOptions{}))
				took = append(took, time.Since(t0))
				if name == "doc" {
					p := json.RawMessage(fmt.Sprintf(`[{"op":"set","path":"/info/rank","value":%d}]`, 1000+i))
					t0 = time.Now()
					must2(a.s.JSONCommit(labCtx, a.id, &JSONBatch{Docs: []JSONEdit{{Key: k, Patch: p}}, Indexes: []string{ix}}))
					one = append(one, time.Since(t0))
				}
			}
			t.Logf("== index of 24 documents of 1 MB, %-4s: made in %v; brought on after an edit p50 %v, p95 %v; edit and index in one decision p50 %v, p95 %v", name, made.Round(time.Microsecond),
				df270Pct(took, 50).Round(time.Microsecond), df270Pct(took, 95).Round(time.Microsecond), df270Pct(one, 50).Round(time.Microsecond), df270Pct(one, 95).Round(time.Microsecond))
			a.s.Close()
		}
	})
}
