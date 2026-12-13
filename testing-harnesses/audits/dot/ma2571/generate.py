from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
sub("p := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), verifyReuseBudget())",
    "p := planWholeOrdinals(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), verifyReuseBudget(), true)")
sub("\tpeak  int64    // most bytes kept between uses\n}",
'''	peak  int64    // most bytes kept between uses
	implicitOrdinals bool  // one fresh read per event, in event order
}

func (p *wholePlan) readOrdinal(q int) int32 {
	if p.implicitOrdinals {
		return int32(q)
	}
	return p.seqR[q]
}''')
sub("func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {",
'''func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {
	return planWholeOrdinals(tbl, ms, at, budget, false)
}

func planWholeOrdinals(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64, compact bool) *wholePlan {''')
sub("\tnrefs := 0\n\tfor j := range ms {","\tnrefs, repeated := 0, false\n\tfor j := range ms {")
sub('''			} else if a, b := root(o), root(int32(j)); a != b {
				parent[max(a, b)] = min(a, b)
			}''','''			} else {
				repeated = true
				if a, b := root(o), root(int32(j)); a != b {
					parent[max(a, b)] = min(a, b)
				}
			}''')
sub("p := &wholePlan{seqM: make([]uint32, 0, nrefs), seqR: make([]int32, 0, nrefs)}",
    "p := &wholePlan{seqM: make([]uint32, 0, nrefs)}")
sub("\t// next use of the same chunk, for each reference",
'''	// With no repeated chunk, event order already gives the full list
	// of fresh reads; the exact ordinal and count arrays are identities.
	// Small plans still use normal slots and keep their explicit counts.
	if compact && !repeated && nrefs >= wholeMinRingReads {
		p.reads = seqC
		p.implicitOrdinals = true
		return p
	}
	p.seqR = make([]int32, 0, nrefs)
	// next use of the same chunk, for each reference''')
sub('''func wholeRunReadSlots(p *wholePlan, workers int) (int, bool) {
	n := len(p.reads)
	if n < 256 || n != len(p.seqR) {
		return n, false
	}
	for i, r := range p.seqR {
		if int(r) != i {
			return n, false
		}
	}''','''const wholeMinRingReads = 256

func wholeRunReadSlots(p *wholePlan, workers int) (int, bool) {
	n := len(p.reads)
	if !p.implicitOrdinals {
		if n < wholeMinRingReads || n != len(p.seqR) {
			return n, false
		}
		for i, r := range p.seqR {
			if int(r) != i {
				return n, false
			}
		}
	}''')
assert s.count("r := p.seqR[q]")==2
s=s.replace("r := p.seqR[q]","r := p.readOrdinal(q)")
Path(sys.argv[2]).write_text(s)
