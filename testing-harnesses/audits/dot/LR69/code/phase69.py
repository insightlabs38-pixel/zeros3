"""Experimental immutable CLR decoder last-phase planning."""
from pathlib import Path
import sys
src,out,*args=sys.argv[1:]
s=Path(src).read_text()
mode=args[0] if args else "phase"
assert mode in ("phase","boundary")
spot=s.index("// Port source: zeros3-z3/clrz3/decode.go\nfunc repCLsortLents")
if mode=="phase":
    s=s[:spot]+'''// The decoder will no longer query groups whose last valid metadata
// stage has passed. Keep all possible IL token groups conservatively.
type repCLDirLife struct {
	row map[[2]int]uint16
	alias map[uint64]uint16
	heap [4]uint16
	pre, all uint16
}

func repCLAliasSig(f *repCLFile, set uint8, excl int) (uint64, bool) {
	var sig uint64
	n:=0
	for _, t:=range repCLSetTables(set) {
		if t==excl || f.Tables[t].Rows==0 {continue}
		n++
		sig=sig<<6|uint64(t+1)
	}
	return sig,n<=10
}

func repCLPlanDirLife(c *repCLCtx, slots, blobSlots []repCLSlot, ilCount int) *repCLDirLife {
	if len(slots)<4096 {return nil}
	var phase [repCLNumTables][repCLNumStreams]uint16
	var tick uint16
	for _, g:=range []struct { stream uint8; tables []int }{
		{repCLStG0a,repCLstageG0a},{repCLStG0b,repCLstageG0b},
	} {
		for _,t:=range g.tables {tick++;phase[t][g.stream]=tick}
	}
	tick++
	blob:=tick
	tick++
	g1:=tick
	for _,t:=range repCLstageG2 {tick++;phase[t][repCLStG2]=tick}
	tick++
	rp:=tick
	tick++
	il:=tick
	p:=&repCLDirLife{row:make(map[[2]int]uint16),alias:make(map[uint64]uint16)}
	record:=func(s *repCLSlot, n uint16, all bool) bool {
		switch s.Sp {
		case repCLSpLayout: return true
		case repCLSpStr:p.heap[0]=max(p.heap[0],n)
		case repCLSpGuid:p.heap[1]=max(p.heap[1],n)
		case repCLSpUS:p.heap[2]=max(p.heap[2],n)
		case repCLSpBlob:
			if all {p.all=max(p.all,n)} else {p.pre=max(p.pre,n)}
		case repCLSpRow:
			key:=[2]int{int(s.Set),int(s.Self)}
			p.row[key]=max(p.row[key],n)
		default:return false
		}
		return true
	}
	// The plan is conservative for self-delta slots, which may not be
	// consumed. Membership is never computed from decoded field values.
	for i:=range slots {
		s:=&slots[i]
		if s.Sp==repCLSpLayout {continue}
		if int(s.Table)>=len(phase)||s.Stream>=repCLNumStreams {return nil}
		n:=phase[s.Table][s.Stream]
		if s.Stream==repCLStG1 {n=g1}
		if s.Stream==repCLStR {n=rp}
		if n==0 || !record(s,n,s.Stream>=repCLStG1) {return nil}
	}
	for i:=range blobSlots {
		if !record(&blobSlots[i],blob,true) {return nil}
	}
	if ilCount!=0 {
		p.heap[2]=il
		for _, set:=range []int{repCLSetTokMethod,repCLSetTokField,repCLSetTokType,repCLSetTokSig,repCLSetTokAny} {
			p.row[[2]int{set,-1}]=il
		}
	}
	for k,n:=range p.row {
		if sig,ok:=repCLAliasSig(c.F,uint8(k[0]),k[1]);ok {
			p.alias[sig]=max(p.alias[sig],n)
		}
	}
	return p
}

func (p *repCLDirLife) release(c *repCLCtx,n uint16) {
	if p==nil {return}
	for k:=range c.rowIdx {if p.row[k]<=n {delete(c.rowIdx,k)}}
	for k:=range c.rowByTables {if p.alias[k]<=n {delete(c.rowByTables,k)}}
	if p.heap[0]<=n {c.strIdx=nil}
	if p.heap[1]<=n {c.guidIdx=nil}
	if p.heap[2]<=n {c.usIdx=nil}
	if p.pre<=n {c.blobPre=nil}
	if p.all<=n {c.blobAll=nil}
}

'''+s[spot:]
    i=s.index("take := func(all []repCLSlot, allBlobs")
    s=s[:i]+'''dirLife := repCLPlanDirLife(c, slots, blobSlots, ilCount)
	var dirPhase uint16
	'''+s[i:]
    i=s.index("take := func(all []repCLSlot, allBlobs")
    j=s.index("return c.err",i)
    s=s[:j]+'''dirPhase++
		dirLife.release(c,dirPhase)
		'''+s[j:]
else:
    i=s.index("if err := take(blobSlots, true")
    j=s.index("c.SigReady()",i)
    s=s[:j]+'''c.blobPre = nil
	'''+s[j:]
    i=s.index("ilSlots, err := repCLcompactILSlotsAt(bodySource")
    s=s[:i]+'''// Table and signature stages are finished; IL may still use #US
	// and token row classes. Keep the row set untouched here.
	c.strIdx,c.guidIdx,c.blobAll=nil,nil,nil
	'''+s[i:]
Path(out).write_text(s)
