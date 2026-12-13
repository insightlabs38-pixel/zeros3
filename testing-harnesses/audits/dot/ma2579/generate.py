from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
replace("type wholePlan struct {\n","type wholePlan struct {\n\tmember8 []uint8\n\tmember16 []uint16\n")
anchor="func (p *wholePlan) readOrdinal(q int) int32 {"
replace(anchor,'''func (p *wholePlan) eventCount() int {
	if p.member8 != nil {
		return len(p.member8)
	}
	if p.member16 != nil {
		return len(p.member16)
	}
	return len(p.seqM)
}

func (p *wholePlan) memberAt(q int) uint32 {
	if p.member8 != nil {
		return uint32(p.member8[q])
	}
	if p.member16 != nil {
		return uint32(p.member16[q])
	}
	return p.seqM[q]
}

'''+anchor)
replace("p := &wholePlan{seqM: make([]uint32, 0, nrefs)}",
'''p := &wholePlan{}
	switch {
	case compact && nrefs >= 4096 && len(ms) <= 1<<8:
		p.member8 = make([]uint8, 0, nrefs)
	case compact && nrefs >= 4096 && len(ms) <= 1<<16:
		p.member16 = make([]uint16, 0, nrefs)
	default:
		p.seqM = make([]uint32, 0, nrefs)
	}''')
replace("			p.seqM = append(p.seqM, uint32(c.j))",
'''			switch {
			case p.member8 != nil:
				p.member8 = append(p.member8, uint8(c.j))
			case p.member16 != nil:
				p.member16 = append(p.member16, uint16(c.j))
			default:
				p.seqM = append(p.seqM, uint32(c.j))
			}''')
a="for q, j := range p.seqM {\n"
assert s.count(a)==2
s=s.replace(a,"for q := range p.eventCount() {\n\t\tj := p.memberAt(q)\n")
Path(sys.argv[2]).write_text(s)
