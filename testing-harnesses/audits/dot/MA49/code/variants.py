#!/usr/bin/env python3
from pathlib import Path
import sys
src = Path(sys.argv[1]).read_text()
dest = Path(sys.argv[2])
modes = set(sys.argv[3:])
assert modes <= {"refine","convert","cost","pin","serial","compressor"}
def repl(old,new):
    global src
    assert src.count(old)==1, old
    src=src.replace(old,new)
def segment(a,b):
    lo=src.index(a)
    hi=src.index(b,lo+len(a))
    return lo,hi,src[lo:hi]
if "refine" in modes:
    repl('''func (x *dwDcoreIndex) MatchLocal(t []byte, loc int) []dwDcoreOp {
	w := x.p.Window
	var ops []dwDcoreOp''', '''func (x *dwDcoreIndex) MatchLocal(t []byte, loc int) []dwDcoreOp {
	return x.matchLocalInto(t, loc, nil)
}

// matchLocalInto takes an empty private operation destination. It does not
// hold the destination or mutate input bytes.
func (x *dwDcoreIndex) matchLocalInto(t []byte, loc int, ops []dwDcoreOp) []dwDcoreOp {
	w := x.p.Window''')
    lo,hi,s=segment("func authRefine(","\n// bestDelta")
    assert s.count("var saved int64")==1 and s.count("for _, r := range x.Match(op.Lit)")==1
    s=s.replace("var saved int64","var saved int64\n\tvar scratch []dwDcoreOp")
    s=s.replace("for _, r := range x.Match(op.Lit) {","scratch = x.matchLocalInto(op.Lit, 0, scratch[:0])\n\t\tfor _, r := range scratch {")
    src=src[:lo]+s+src[hi:]
if "convert" in modes:
    repl('''func xdFromDw(ops []dwDcoreOp) []xdOp {
	out := make([]xdOp, len(ops))''','''func xdFromDw(ops []dwDcoreOp) []xdOp {
	return xdFromDwInto(ops, make([]xdOp, len(ops)))
}

// The encoder consumes the converted descriptors before returning. Their
// literals still point into immutable input, never the descriptor buffer.
func xdFromDwInto(ops []dwDcoreOp, out []xdOp) []xdOp {
	if cap(out) < len(ops) {
		out = make([]xdOp, len(ops))
	}
	out = out[:len(ops)]''')
    repl("\tvar bestSrcs []xdSrc\n\tfor _, k := range order {", "\tvar bestSrcs []xdSrc\n\tvar xdScratch []xdOp\n\tfor _, k := range order {")
    repl("\t\tblob, refs, err := xdEncodeOpsPol(ss, xdFromDw(tries[k].ops), target, o.sha, pol.xdOpts())",
         "\t\txdScratch = xdFromDwInto(tries[k].ops, xdScratch)\n\t\tblob, refs, err := xdEncodeOpsPol(ss, xdScratch, target, o.sha, pol.xdOpts())")
if {"cost","pin"} & modes:
    lo,hi,s=segment("func (m *authMigrator) deltaAddedBytes(","\n// allocatedWindowDelta")
    old=s[:s.index("\n\ttargetChunks :=")]
    decl="type authDeltaPriceWork struct {\n"
    if "cost" in modes:
        decl += "\ttarget map[[32]byte]bool // immutable for this one target\n"
    if "pin" in modes:
        decl += "\tpins map[int]int64 // validated structural record size only\n"
    decl+="}\n\n"
    prefix=old+"\n\treturn m.deltaAddedBytesWithWork(o, rec, blob, pins, comp, nil)\n}\n\n"
    s=decl+prefix+s.replace("deltaAddedBytes(","deltaAddedBytesWithWork(",1).replace("comp *packCompressor)","comp *packCompressor, work *authDeltaPriceWork)",1)
    if "cost" in modes:
        a=s.index("\ttargetChunks :=")
        b=s.index("\n\tvar added",a)
        orig=s[a:b].replace("targetChunks :=","targetChunks =",1)
        s=s[:a]+'''	var targetChunks map[[32]byte]bool
	if work != nil {
		targetChunks = work.target
	}
	if targetChunks == nil {
'''+ "\n".join("\t"+line for line in orig.splitlines()) + '''
		if work != nil {
			work.target = targetChunks
		}
	}'''+s[b:]
    if "pin" in modes:
        a=s.index("\t\tpin, err := authPinFor(base)")
        b=s.index("\n\t}\n\treturn added, nil",a)
        orig=s[a:b].replace("\t\tadded += int64(len(body))","\t\tn = int64(len(body))")
        s=s[:a]+'''		var n int64
		if work != nil {
			n = work.pins[j]
		}
		if n == 0 {
'''+ "\n".join("\t"+line for line in orig.splitlines()) + '''
			if work != nil {
				if work.pins == nil {work.pins = make(map[int]int64)}
				work.pins[j] = n
			}
		}
		added += n'''+s[b:]
    src=src[:lo]+s+src[hi:]
    lo,hi,s=segment("func (m *authMigrator) bestDelta(","\n// source returns")
    assert s.count("m.deltaAddedBytes(")==2
    s=s.replace("\tvar best *authCand","\tvar costWork authDeltaPriceWork\n\tvar best *authCand",1)
    s=s.replace("m.deltaAddedBytes(","m.deltaAddedBytesWithWork(").replace(", comp)",", comp, &costWork)")
    src=src[:lo]+s+src[hi:]
if "serial" in modes:
    lo,hi,s=segment("func (m *authMigrator) bestDelta(","\n// source returns")
    a=s.index("\tsem := make(chan struct{}")
    b=s.index("\n\torder := make",a)
    src=src[:lo]+s[:a]+'''	match := func(k int) {
		x, err := m.idx.get(srcs[k].sha, srcs[k].data, prm)
		if err != nil {
			return
		}
		xs[k] = x
		ops := x.Match(target)
		tries[k] = try{ops: ops, sel: []int{k}, est: dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{})}
	}
	workers := max(1, pol.workers())
	if workers == 1 {
		for k := range srcs {
			match(k)
		}
	} else {
		sem := make(chan struct{}, workers)
		var wg sync.WaitGroup
		for k := range srcs {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer func() { <-sem; wg.Done() }()
				match(k)
			}()
		}
		wg.Wait()
	}
'''+s[b:]+src[hi:]
if "compressor" in modes:
    marker = "\tdryRep       bool // planning: representation candidates are built in memory, not staged (B7)"
    repl(marker, marker+"\n\tdeltaPriceCompressor *packCompressor // private to the serial authority migration pass")
    repl("// bestDelta matches each candidate", """// deltaCompressor is a per-pass workspace. Only the serial planner prices
// output, and the estimator consumes lengths before the next Encode resets it.
func (m *authMigrator) deltaCompressor() *packCompressor {
	if m.pol.PriceCurrentStorage {
		return nil
	}
	if m.deltaPriceCompressor == nil {
		m.deltaPriceCompressor = newPackCompressor()
	}
	return m.deltaPriceCompressor
}

// bestDelta matches each candidate""")
    lo,hi,s=segment("func (m *authMigrator) bestDelta(","\n// source returns")
    assert s.count("newCompressor(!pol.PriceCurrentStorage)")==1
    src=src[:lo]+s.replace("newCompressor(!pol.PriceCurrentStorage)","m.deltaCompressor()")+src[hi:]
    lo,hi,s=segment("func (m *authMigrator) process(","\nfunc (m *authMigrator) commit(")
    assert s.count("newCompressor(!pol.PriceCurrentStorage)")==1
    src=src[:lo]+s.replace("newCompressor(!pol.PriceCurrentStorage)","m.deltaCompressor()")+src[hi:]
dest.write_text(src)
