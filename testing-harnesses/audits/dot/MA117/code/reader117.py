"""Optimize independent CLR decoder table walks without changing slot order."""
from pathlib import Path
import sys
src,out,*opts=sys.argv[1:]
s=Path(src).read_text()
i=s.index('// ---- reference stages',s.index('func repCLnewCtxDecode'))
j=s.index('// Port source: zeros3-z3/clrz3/decode.go\nfunc repCLsortLents',i)
b=s[i:j]
if "filter" in opts:
    old='s.Sp == repCLSpLayout || selfDone[s.Off] || !keep(s)'
    assert b.count(old)==1
    b=b.replace(old,'s.Sp == repCLSpLayout || !keep(s) || selfDone[s.Off]')
if "spans" in opts:
    old='pos := [repCLNumStreams][]byte{}'
    assert b.count(old)==1
    b=b.replace(old,'''type tableSpan struct { start, end int }
	var span [repCLNumTables]tableSpan
	ordered := true
	for i:=0;i<len(slots); {
		t:=int(slots[i].Table)
		if t>=len(span)||span[t].end!=0 {
			ordered=false
			break
		}
		end:=i+1
		for end<len(slots)&&slots[end].Table==slots[i].Table {end++}
		span[t]=tableSpan{i,end}
		i=end
	}
	tableSlots:=func(t int) []repCLSlot {
		if !ordered {return slots}
		a:=span[t]
		return slots[a.start:a.end]
	}
	pos := [repCLNumStreams][]byte{}''')
    assert b.count('take(slots, false, func(s *repCLSlot) bool { return s.Stream == st && int(s.Table) == tt })')==1
    b=b.replace('take(slots, false, func(s *repCLSlot) bool { return s.Stream == st && int(s.Table) == tt })','take(tableSlots(t), false, func(s *repCLSlot) bool { return s.Stream == st && int(s.Table) == tt })')
    assert b.count('take(slots, true, func(s *repCLSlot) bool { return s.Stream == repCLStG2 && int(s.Table) == tt })')==1
    b=b.replace('take(slots, true, func(s *repCLSlot) bool { return s.Stream == repCLStG2 && int(s.Table) == tt })','take(tableSlots(t), true, func(s *repCLSlot) bool { return s.Stream == repCLStG2 && int(s.Table) == tt })')
Path(out).write_text(s[:i]+b+s[j:])
