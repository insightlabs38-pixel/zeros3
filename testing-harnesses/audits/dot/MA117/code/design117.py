"""Independent CLR encoder lifetime and reference grouping variants."""
from pathlib import Path
import sys
src,dst,*ops=sys.argv[1:]
s=Path(src).read_text()
o=set(ops)
if o-{"probe","reset","encoder-off","typed","linear"}:raise ValueError(o)
i=s.index("func repCLEncodeAt(")
clear0="clearIndexes := func() {\n\t\tc.rowIdx = map[[2]int]*repIXClassIndex{}"
j=s.index(clear0,i)
if "reset" in o:
    s=s[:j]+s[j:].replace(clear0,clear0+"\n\t\tclear(c.rowByTables)",1)
if "probe" in o:
    s=s[:j]+s[j:].replace("clearIndexes := func() {","clearIndexes := func() {\n\t\tif ma117IndexProbe != nil { ma117IndexProbe(c, false) }",1)
    desc='''		c.blobAll = nil
	}
	refKey'''
    repl='''		c.blobAll = nil
		if ma117IndexProbe != nil { ma117IndexProbe(c, true) }
	}
	refKey'''
    assert desc in s[j:]
    s=s[:j]+s[j:].replace(desc,repl,1)
if "encoder-off" in o:
    z=s.index("\n",s.index("rowByTables map[uint64]*repIXClassIndex"))
    s=s[:z]+"\n\tnoRowAliases bool"+s[z:]
    i=s.index("func (c *repCLCtx) rowIndexEx")
    j=s.index("\n}\n",i)
    p=s[i:j]
    p=p.replace("if seen <= 10 {","if !c.noRowAliases && seen <= 10 {")
    assert p.count("!c.noRowAliases")==2
    s=s[:i]+p+s[j:]
    i=s.index("func repCLEncodeAt(")
    j=s.index("c.Auto = cfg.Auto",i)+len("c.Auto = cfg.Auto")
    s=s[:j]+"\n\tc.noRowAliases = true"+s[j:]
old="sort.Slice(refOrder, func(i, j int) bool { return refKey(&all[refOrder[i]]) < refKey(&all[refOrder[j]]) })"
if "typed" in o:
    assert s.count(old)==1
    s=s.replace(old,"slices.SortFunc(refOrder, func(i, j uint32) int { return cmp.Compare(refKey(&all[i]), refKey(&all[j])) })",1)
if "linear" in o:
    sortblock='''	refOrder := make([]uint32, 0, len(all))
	for i, s := range all {
		if s.Sp != repCLSpLayout && !selfDelta[s.Off] {
			refOrder = append(refOrder, uint32(i))
		}
	}
	'''+old
    assert s.count(sortblock)==1
    s=s.replace(sortblock,'''	counts := make(map[uint64]int, 32)
	groupKeys := make([]uint64, 0, 32)
	nRefs := 0
	for i := range all {
		s := &all[i]
		if s.Sp == repCLSpLayout || selfDelta[s.Off] {
			continue
		}
		k := refKey(s)
		if counts[k] == 0 {
			groupKeys = append(groupKeys, k)
		}
		counts[k]++
		nRefs++
	}
	slices.Sort(groupKeys)
	off := 0
	for _, k := range groupKeys {
		n := counts[k]
		counts[k] = off
		off += n
	}
	refOrder := make([]uint32, nRefs)
	for i := range all {
		s := &all[i]
		if s.Sp == repCLSpLayout || selfDelta[s.Off] {
			continue
		}
		k := refKey(s)
		pos := counts[k]
		refOrder[pos] = uint32(i)
		counts[k] = pos + 1
	}''',1)
Path(dst).write_text(s)
