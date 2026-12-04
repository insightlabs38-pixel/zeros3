//go:build f19

package main

// F19 write-time representation harness (research, not a regression test). Replays a chronological trace
// (code/make_trace.py: put / delete / prune ops in epochs) into a fresh store through the in-process PutObject,
// DeleteObject and history-prune paths, and runs one lane's write-time action:
//
//	cdc    nothing (the deferred reference: optimize happens only in a later drain)
//	epoch  DF27 analog: at each epoch end, one default serve-policy optimize pass over the families written in it
//	ard    arrival-time reverse delta: after a PUT replaces a key's content, one key-scoped optimize pass whose only
//	       candidate is the archived predecessor encoded against the arriving content (newest stays CDC)
//	fwd    arrival-time forward delta: the arriving content encoded against its predecessor (order oldest)
//
// Receipts (JSONL): one line per op (PUT latency and CPU, action latency, CPU and report), one per epoch
// (allocation, cumulative CPU), one summary. F19_SNAP: after each epoch the store is closed, copied to
// F19_SNAP/e<N> and reopened (online-maintenance time series is drained from the copies afterwards).
//
//	F19_TRACE F19_CORPUS F19_SPLIT F19_STORE F19_LANE F19_OUT [F19_SNAP] [F19_ACTION: action if not the lane label]
//
// go test -tags f19 -run TestF19Trace -count=1 -timeout 0

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f19Op struct {
	seq, epoch             int
	op, key, fam, name     string
	size                   int64
	sha, arg               string
}

func f19Trace(t testing.TB) []f19Op {
	f, err := os.Open(os.Getenv("F19_TRACE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []f19Op
	sc := bufio.NewScanner(f)
	sc.Scan()
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		for len(r) < 9 {
			r = append(r, "")
		}
		seq, _ := strconv.Atoi(r[0])
		ep, _ := strconv.Atoi(r[1])
		size, _ := strconv.ParseInt(r[6], 10, 64)
		out = append(out, f19Op{seq, ep, r[2], r[3], r[4], r[5], size, r[7], r[8]})
	}
	return out
}

func f19CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

func f19Alloc(root string) int64 {
	var n int64
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if fi.IsDir() && (fi.Name() == "plan-cache" || fi.Name() == "remote-cache") {
			return filepath.SkipDir
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && !fi.IsDir() {
			n += st.Blocks * 512
		}
		return nil
	})
	return n
}

type f19Rec struct {
	w *os.File
}

func (r f19Rec) emit(rec map[string]any) {
	b, _ := json.Marshal(rec)
	r.w.Write(append(b, '\n'))
}

// f19Pair: the arriving content and its predecessor of the PUT being processed (the hooks read them).
var f19New, f19Prev [32]byte

func f19ARDHook(g *rgGraph, v int32) rgCandSet {
	if g.nodes[v].sha != f19Prev {
		return rgCandSet{}
	}
	if b, ok := g.idx[f19New]; ok && b != v {
		return rgCandSet{singles: []int32{b}}
	}
	return rgCandSet{}
}

func f19FwdHook(g *rgGraph, v int32) rgCandSet {
	if g.nodes[v].sha != f19New {
		return rgCandSet{}
	}
	if b, ok := g.idx[f19Prev]; ok && b != v {
		return rgCandSet{singles: []int32{b}}
	}
	return rgCandSet{}
}

// f19ARDStarHook: every retained version of the key (each live in-scope node but the arriving one) is offered the
// arriving content as its only base (re-root the key's history on the new newest; one encode per retained version).
func f19ARDStarHook(g *rgGraph, v int32) rgCandSet {
	nd := g.nodes[v]
	if nd.sha == f19New || !nd.live || nd.fixed || nd.obj == nil {
		return rgCandSet{}
	}
	if b, ok := g.idx[f19New]; ok {
		return rgCandSet{singles: []int32{b}}
	}
	return rgCandSet{}
}

// f19Sketch is a write-time similarity feature computed from the bytes in hand at PUT: a gear rolling hash over the
// content, sampled where the hash's low 6 bits are zero (about one sample per 64 bytes, content defined), keeping the
// 128 smallest mixed sample values (bottom-k MinHash).
var f19Gear = func() (g [256]uint64) {
	x := uint64(0x9e3779b97f4a7c15)
	for i := range g {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		g[i] = x
	}
	return
}()

func f19Sketch(b []byte) []uint64 {
	const k = 128
	var h uint64
	set := map[uint64]bool{}
	for _, c := range b {
		h = h<<1 + f19Gear[c]
		if h&63 == 0 {
			m := h * 0xff51afd7ed558ccd
			m ^= m >> 33
			set[m] = true
		}
	}
	out := make([]uint64, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	slices.Sort(out)
	if len(out) > k {
		out = out[:k]
	}
	return out
}

// f19Jaccard estimates the resemblance of two contents from their bottom-k sketches.
func f19Jaccard(a, b []uint64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	k := min(len(a), len(b))
	i, j, n, both := 0, 0, 0, 0
	for n < k && i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			both++
			i, j = i+1, j+1
		case a[i] < b[j]:
			i++
		default:
			j++
		}
		n++
	}
	return float64(both) / float64(k)
}

func f19Summ(rep OptimizeReport) map[string]any {
	return map[string]any{"encodes": rep.Encodes, "encode_s": rep.EncodeSeconds, "cand_s": rep.CandidateSeconds,
		"search_s": rep.SearchSeconds, "apply_s": rep.ApplySeconds, "applied": rep.Applied, "failed": rep.Failed,
		"written": rep.Written, "nodes": rep.Nodes, "live": rep.Live, "cur": rep.Current.Bytes, "planned": rep.Planned.Bytes,
		"changes": len(rep.Changes)}
}

func TestF19Trace(t *testing.T) {
	root, lane, act := os.Getenv("F19_STORE"), os.Getenv("F19_LANE"), os.Getenv("F19_ACTION")
	if act == "" {
		act = lane // the label may differ from the action (e.g. a lane run with ingest compression)
	}
	if root == "" {
		t.Skip("F19_STORE unset")
	}
	os.RemoveAll(root)
	ops := f19Trace(t)
	out, err := os.OpenFile(os.Getenv("F19_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	rec := f19Rec{out}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cur := map[string][32]byte{} // key -> current content
	dirty := map[optScope]bool{}
	sketches := map[[32]byte][]uint64{}
	gate := 0.0
	if v, err := strconv.ParseFloat(os.Getenv("F19_GATE"), 64); err == nil {
		gate = v // admission: skip the write-time action when the estimated resemblance is below this
	}
	var putCPU, actCPU, putWall, actWall, maintCPU float64
	var logical int64
	snap := os.Getenv("F19_SNAP")
	endEpoch := func(e int) {
		if act == "epoch" && len(dirty) > 0 {
			pol := defaultServeOptimizePolicy()
			for sc := range dirty {
				pol.scopes = append(pol.scopes, sc)
			}
			c0, w0 := f19CPU(), time.Now()
			rep, err := s.AuthorityOptimize(ctx, pol)
			c, w := f19CPU()-c0, time.Since(w0).Seconds()
			actCPU, actWall = actCPU+c, actWall+w
			r := map[string]any{"kind": "F19_ACT", "lane": lane, "epoch": e, "scopes": len(dirty), "cpu_s": c, "wall_s": w}
			if err != nil {
				r["err"] = err.Error()
			} else {
				r["rep"] = f19Summ(rep)
			}
			rec.emit(r)
			clear(dirty)
		}
		rec.emit(map[string]any{"kind": "F19_EPOCH", "lane": lane, "epoch": e, "alloc": f19Alloc(root), "logical": logical,
			"put_cpu_s": putCPU, "act_cpu_s": actCPU, "maint_cpu_s": maintCPU, "put_wall_s": putWall, "act_wall_s": actWall})
		if snap != "" {
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(snap, "e"+strconv.Itoa(e))
			os.RemoveAll(dst)
			if b, err := exec.Command("cp", "-a", root, dst).CombinedOutput(); err != nil {
				t.Fatalf("snapshot: %v %s", err, b)
			}
			if s, err = OpenStore(root); err != nil {
				t.Fatal(err)
			}
		}
	}
	ep := 0
	for _, o := range ops {
		if o.epoch != ep {
			endEpoch(ep)
			ep = o.epoch
		}
		switch o.op {
		case "put":
			data, err := os.ReadFile(filepath.Join(os.Getenv("F19_CORPUS"), os.Getenv("F19_SPLIT"), o.fam, o.name))
			if err != nil {
				t.Fatal(err)
			}
			c0, w0 := f19CPU(), time.Now()
			if _, err := s.PutObject("b", o.key, data, "application/octet-stream", nil); err != nil {
				t.Fatalf("%s: %v", o.key, err)
			}
			pc, pw := f19CPU()-c0, time.Since(w0).Seconds()
			putCPU, putWall, logical = putCPU+pc, putWall+pw, logical+int64(len(data))
			r := map[string]any{"kind": "F19_PUT", "lane": lane, "seq": o.seq, "epoch": o.epoch, "fam": o.fam, "key": o.key,
				"size": len(data), "put_cpu_s": pc, "put_wall_s": pw, "arg": o.arg}
			nsha, _ := hex.DecodeString(o.sha)
			sc0 := f19CPU()
			if sketches[[32]byte(nsha)] == nil {
				sketches[[32]byte(nsha)] = f19Sketch(data)
			}
			r["sketch_cpu_s"] = f19CPU() - sc0
			prev, had := cur[o.key]
			if had && prev != [32]byte(nsha) {
				r["resemblance"] = f19Jaccard(sketches[prev], sketches[[32]byte(nsha)])
			}
			cur[o.key] = [32]byte(nsha)
			dirty[optScopeOf("b\x00"+o.key)] = true
			skip := had && gate > 0 && f19Jaccard(sketches[prev], sketches[[32]byte(nsha)]) < gate
			if skip {
				r["gated"] = true
			}
			if (act == "ard" || act == "fwd" || act == "ardstar") && had && prev != [32]byte(nsha) && !skip {
				f19Prev, f19New = prev, [32]byte(nsha)
				pol := defaultServeOptimizePolicy()
				pol.Bucket, pol.Prefix, pol.AllowRep = "b", o.key, false
				pol.discover = f19ARDHook
				if act == "fwd" {
					pol.Order, pol.discover = "oldest", f19FwdHook
				}
				if act == "ardstar" {
					pol.discover = f19ARDStarHook
				}
				c0, w0 := f19CPU(), time.Now()
				rep, err := s.AuthorityOptimize(ctx, pol)
				c, w := f19CPU()-c0, time.Since(w0).Seconds()
				actCPU, actWall = actCPU+c, actWall+w
				r["act_cpu_s"], r["act_wall_s"] = c, w
				if err != nil {
					r["act_err"] = err.Error()
				} else {
					r["rep"] = f19Summ(rep)
				}
			}
			rec.emit(r)
		case "delete":
			if err := s.DeleteObject("b", o.key); err != nil {
				t.Fatalf("delete %s: %v", o.key, err)
			}
			delete(cur, o.key)
			rec.emit(map[string]any{"kind": "F19_DEL", "lane": lane, "seq": o.seq, "key": o.key})
		case "prune":
			keep := 2
			c0 := f19CPU()
			res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: o.key, KeepLast: &keep})
			if err == nil {
				err = s.ApplyHistoryPrune(&res)
			}
			if err != nil {
				t.Fatalf("prune %s: %v", o.key, err)
			}
			maintCPU += f19CPU() - c0
			rec.emit(map[string]any{"kind": "F19_PRUNE", "lane": lane, "seq": o.seq, "key": o.key, "versions": len(res.Versions)})
		}
	}
	endEpoch(ep)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	rec.emit(map[string]any{"kind": "F19_SUMMARY", "lane": lane, "ops": len(ops), "logical": logical, "alloc": f19Alloc(root),
		"put_cpu_s": putCPU, "act_cpu_s": actCPU, "put_wall_s": putWall, "act_wall_s": actWall, "maint_cpu_s": maintCPU})
}
