#!/usr/bin/env python3
"""lab.py ZEROS3.GO OUT.GO: the engine plus event counters and a CPU profile (never part of the engine).
DF128_LOG=FILE appends one JSON line per event: slice, idx (index build), load (decode for planning), match, enc.
Contents are named by SHA-256 prefix (idx: a 64-bit hash of its bases). DF128_PROF=PREFIX writes one CPU profile per optimizer slice."""
import re, sys
src = open(sys.argv[1]).read()
def sub(old, new, n=1):
    global src
    assert src.count(old) >= 1, old
    src = src.replace(old, new, n)
def wrap(name, sig_re, call, ret, body):
    """rename func and add a wrapper"""
    global src
    m = re.search(r"^func " + sig_re + r".*\{$", src, re.M)
    assert m, name
    line = m.group(0)
    src = src.replace(line, line.replace(name + "(", name + "L0(", 1), 1)
    src += "\n" + line + "\n" + body + "\n}\n"
sub('import (', 'import (\n\tlabpp "runtime/pprof"\n\tlabmh "hash/maphash"')
src += '''
var labMu sync.Mutex
var labF *os.File
var labSlice atomic.Int64
var labApply atomic.Bool
var labSeed = labmh.MakeSeed()
func init() {
	if p := os.Getenv("DF128_LOG"); p != "" { labF, _ = os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) }
}
func labEv(k string, f string, a ...any) {
	if labF == nil { return }
	labMu.Lock(); defer labMu.Unlock()
	fmt.Fprintf(labF, "{\\"e\\":%q,\\"pid\\":%d,\\"s\\":%d,\\"ap\\":%v,%s}\\n", k, os.Getpid(), labSlice.Load(), labApply.Load(), fmt.Sprintf(f, a...))
}
func labCPU() float64 { var r syscall.Rusage; syscall.Getrusage(0, &r); return float64(r.Utime.Sec+r.Stime.Sec) + float64(r.Utime.Usec+r.Stime.Usec)/1e6 }
'''
wrap("AuthorityOptimize", r"\(s \*Store\) AuthorityOptimize\(", "", "", '''	labSlice.Add(1); labApply.Store(false); c0 := labCPU()
	if p := os.Getenv("DF128_PROF"); p != "" {
		if f, err := os.Create(fmt.Sprintf("%s.%d.%d.pb.gz", p, os.Getpid(), labSlice.Load())); err == nil && labpp.StartCPUProfile(f) == nil { defer func() { labpp.StopCPUProfile(); f.Close() }() }
	}
	r, err := s.AuthorityOptimizeL0(ctx, pol)
	var sc []string
	for _, x := range pol.scopes { sc = append(sc, fmt.Sprint(x)) }
	b, _ := json.Marshal(map[string]any{"scopes": sc, "nodes": r.Nodes, "applied": r.Applied, "retired": r.Retired, "failed": r.Failed, "deferred": r.Deferred, "work": r.WorkBytes, "encodes": r.Encodes, "cand_s": r.CandidateSeconds, "search_s": r.SearchSeconds, "apply_s": r.ApplySeconds, "sec": r.Seconds, "cpu": labCPU()-c0, "reuse": r.Reuse, "disc": r.Discovery})
	labEv("slice", "\\"r\\":%s", b)
	return r, err''')
wrap("apply", r"\(g \*rgGraph\) apply\(", "", "", '''	labApply.Store(true); defer labApply.Store(false)
	return g.applyL0(ctx, e, rep)''')
wrap("dwDcoreBuildIndexInto", r"dwDcoreBuildIndexInto\(", "", "", '''	t := time.Now()
	x, err := dwDcoreBuildIndexIntoL0(bases, p, recycle)
	if labF != nil { d := time.Since(t); var h labmh.Hash; h.SetSeed(labSeed); n := 0; for _, b := range bases { h.Write(b); n += len(b) }; labEv("idx", "\\"id\\":\\"%x\\",\\"n\\":%d,\\"k\\":%d,\\"ns\\":%d", h.Sum64(), n, len(bases), d.Nanoseconds()) }
	return x, err''')
wrap("MatchLocal", r"\(x \*dwDcoreIndex\) MatchLocal\(", "", "", '''	t0 := time.Now()
	o := x.MatchLocalL0(t, loc)
	if labF != nil && len(t) > 4096 { labEv("match", "\\"n\\":%d,\\"loc\\":%d,\\"ns\\":%d", len(t), loc, time.Since(t0).Nanoseconds()) }
	return o''')
wrap("xdEncodeOpsPol", r"xdEncodeOpsPol\(", "", "", '''	t := time.Now()
	b, r, err := xdEncodeOpsPolL0(bases, ops, target, sum, o)
	if labF != nil { bs := ""; for _, x := range bases { bs += fmt.Sprintf("%x.", x.sha[:4]) }; labEv("enc", "\\"t\\":\\"%x\\",\\"b\\":%q,\\"n\\":%d,\\"out\\":%d,\\"ns\\":%d", sum[:6], bs, len(target), len(b), time.Since(t).Nanoseconds()) }
	return b, r, err''')
wrap("manifestBytes", r"\(s \*Store\) manifestBytes\(", "", "", '''	t := time.Now()
	b, err := s.manifestBytesL0(man)
	if labF != nil { labEv("load", "\\"id\\":%q,\\"n\\":%d,\\"ns\\":%d", man.ObjectSHA256[:12], len(b), time.Since(t).Nanoseconds()) }
	return b, err''')
# trials: estimate, envelope, the target's CDC price, and which envelopes a solve selected
sub("			o, err := g.deltaOpt(nd, tr.blob, authPieceEnds(tr.blob), used, g.pol.Locality[k], false, comp, tr.copies)\n", """			o, err := g.deltaOpt(nd, tr.blob, authPieceEnds(tr.blob), used, g.pol.Locality[k], false, comp, tr.copies)
			if labF != nil && err == nil {
				var cdc, ph int64
				for _, q := range nd.opts { if q.kind == rgCDC { for _, c := range q.comps { cdc += g.cphys[c] } } }
				for _, c := range o.comps { ph += g.cphys[c] }
				b := ""; for _, u := range j.bases { b += fmt.Sprintf("%x.", g.nodes[u].sha[:4]) }
				labEv("trial", "\\"t\\":\\"%x\\",\\"o\\":\\"%x\\",\\"n\\":%d,\\"est\\":%d,\\"out\\":%d,\\"phys\\":%d,\\"cdc\\":%d,\\"ns\\":%d,\\"b\\":%q,\\"live\\":%v", nd.sha[:6], o.sum[:6], nd.size, dwDcoreEstimateProgram(tr.ops, dwDcoreEstimateOpts{}).Est, len(tr.blob), ph, cdc, tr.ns, b, nd.live)
			}
""")
wrap("solve", r"\(g \*rgGraph\) solve\(", "", "", '''	e, n := g.solveL0(alg, readWeight)
	if labF != nil && alg == g.pol.Algorithm {
		for v, nd := range g.nodes { if v < len(e.sel) && e.sel[v] >= 0 && e.req[v] > 0 { if o := e.opt(int32(v)); o.kind == rgDelta { labEv("sel", "\\"t\\":\\"%x\\",\\"o\\":\\"%x\\"", nd.sha[:6], o.sum[:6]) } } }
	}
	return e, n''')
open(sys.argv[2], "w").write(src)
