package main

// F7-B: the DF24 "stale verified content" scenario, measured end to end. Overlay this file into a
// detached worktree of the audited source (code/overlay.sh) and run with -run TestF7Rot.
//
// A chunk that only one base content holds is overwritten in place after this process has read
// (and the store chunk cache may have admitted) it. The optimizer then applies its plan in the
// same process. The test records, per content (every version node of the graph, not only live
// keys): whether it reads exactly, fails, or reads WRONG bytes, before the rot, after the rot,
// after the apply, after a fresh reopen, after the exclusive reclaim (gc+repack+compact), and
// whether deep verify notices. F7_ROT_NOCC=1 disables the store chunk cache (control).

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"testing"
)

type f7Content struct {
	sha  [32]byte
	man  manifestV1
	want []byte
}

func f7ReadState(s *Store, c f7Content) string {
	rd := s.openObjectReader(c.man, byteRange{0, int64(len(c.want)) - 1})
	defer rd.close()
	var got []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "fail"
		}
		got = append(got, b...)
	}
	if !bytes.Equal(got, c.want) {
		return "WRONG"
	}
	return "ok"
}

func f7States(s *Store, cs []f7Content) map[string]string {
	out := map[string]string{}
	for _, c := range cs {
		out[hex.EncodeToString(c.sha[:6])] = f7ReadState(s, c)
	}
	return out
}

func f7Emit(t *testing.T, kv map[string]any) {
	b, _ := json.Marshal(kv)
	t.Logf("F7JSON %s", b)
	if p := os.Getenv("F7_RAW"); p != "" {
		f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
}

func TestF7RotSameProcess(t *testing.T) {
	if os.Getenv("F7_ROT_NOCC") != "" {
		t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	}
	l := df24Lab(t)
	dry := df24Optimize(t, l, df24NoCache(OptimizePolicy{}))
	var base string
	for _, c := range dry.Changes {
		if len(c.Bases) > 0 {
			base = c.Bases[0]
			break
		}
	}
	if base == "" {
		t.Fatal("nothing planned")
	}
	g := df24Graph(t, l.s, df24NoCache(OptimizePolicy{}))
	holders := map[string]int{}
	var cs []f7Content
	for _, nd := range g.nodes {
		if nd.obj == nil {
			continue
		}
		for _, c := range nd.obj.man.Chunks {
			holders[c.SHA256]++
		}
		want, err := l.s.manifestBytes(nd.obj.man)
		if err != nil {
			t.Fatal(err)
		}
		cs = append(cs, f7Content{nd.sha, nd.obj.man, want})
	}
	sort.Slice(cs, func(i, j int) bool { return bytes.Compare(cs[i].sha[:], cs[j].sha[:]) < 0 })
	var sum [32]byte
	found := false
	for _, nd := range g.nodes {
		if nd.obj == nil || fmt.Sprintf("%x", nd.sha[:6]) != base {
			continue
		}
		for _, c := range nd.obj.man.Chunks {
			if holders[c.SHA256] == 1 {
				sum, found = chunkSumHex(t, c.SHA256), true
				break
			}
		}
	}
	if !found {
		t.Fatalf("base %s has no chunk of its own", base)
	}
	// Warm: read every content twice so the chunk cache (if on) admits re-read chunks.
	before := f7States(l.s, cs)
	f7States(l.s, cs)
	_, cached := l.s.ccache.get(&sum)
	corruptChunkAnyLayout(t, l.s, sum)
	_, casErr := l.s.casRead(sum)
	afterRot := f7States(l.s, cs)
	pol := df24NoCache(OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true}})
	rep, err := l.s.AuthorityOptimize(context.Background(), df24Policy(pol))
	var rotten []string
	targets := map[string]bool{}
	for _, c := range rep.Changes {
		if slices.Contains(c.Bases, base) && c.Status == "done" {
			rotten = append(rotten, c.SHA[:12])
			targets[c.SHA[:12]] = true
		}
	}
	// A fresh full proof (scan context: no store chunk cache) of each published record on the rotten base.
	proofs := map[string]string{}
	for _, c := range cs {
		hx := hex.EncodeToString(c.sha[:6])
		if !targets[hx] {
			continue
		}
		rec, lerr := l.s.authLoad(c.sha)
		if lerr != nil || rec == nil {
			proofs[hx] = fmt.Sprintf("no record: %v", lerr)
			continue
		}
		if _, _, perr := l.s.authProve(rec, 0); perr != nil {
			proofs[hx] = "proof fails: " + perr.Error()
		} else {
			proofs[hx] = "proof ok"
		}
	}
	afterApply := f7States(l.s, cs)
	l.offline(func() {})
	reopened := f7States(l.s, cs)
	l.reclaim()
	reclaimed := f7States(l.s, cs)
	vres, verr := l.s.Verify(true)
	issues := len(vres.Issues)
	count := func(m map[string]string) (ok, fail, wrong int) {
		for _, v := range m {
			switch v {
			case "ok":
				ok++
			case "fail":
				fail++
			default:
				wrong++
			}
		}
		return
	}
	row := map[string]any{"test": "F7RotSameProcess", "nocc": os.Getenv("F7_ROT_NOCC") != "", "contents": len(cs),
		"rot_chunk": hex.EncodeToString(sum[:6]), "rot_base": base, "chunk_cached_before_rot": cached,
		"casread_after_rot_err": fmt.Sprint(casErr), "apply_err": fmt.Sprint(err), "applied": rep.Applied, "failed": rep.Failed,
		"published_on_rotten_base": rotten, "fresh_proofs": proofs, "verify_err": fmt.Sprint(verr), "verify_issues": issues}
	for name, m := range map[string]map[string]string{"before": before, "after_rot": afterRot, "after_apply": afterApply, "reopened": reopened, "reclaimed": reclaimed} {
		o, f, w := count(m)
		row[name] = map[string]int{"ok": o, "fail": f, "wrong": w}
	}
	row["reclaimed_states"] = reclaimed
	var chg []string
	for _, c := range rep.Changes {
		chg = append(chg, fmt.Sprintf("%s %s->%s bases=%v depth=%d %s", c.SHA[:12], c.From, c.To, c.Bases, c.Depth, c.Status))
	}
	row["changes"] = chg
	f7Emit(t, row)
	for _, m := range []map[string]string{afterRot, afterApply, reopened, reclaimed} {
		if _, _, w := count(m); w > 0 {
			t.Fatalf("WRONG bytes served: %v", m)
		}
	}
	_, f0, _ := count(afterRot)
	if _, f1, _ := count(reclaimed); f1 > f0 {
		t.Errorf("rot amplification: %d contents unreadable after rot, %d after apply+reclaim", f0, f1)
	}
}
