from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type rebalanceOptions struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tauditDryTotals bool'+s[b:]
a=s.index('func (s *Store) rebalance(rr ');b=s.index('\n\t// Apply. Counters',a)
q=s[a:b]
old='''	for _, sum := range slices.SortedFunc(maps.Keys(loose), func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
		w, _ := tg.of(sum)
		size := loose[sum]'''
assert q.count(old)==1
q=q.replace(old,'''	useTotals := !opt.Apply && opt.auditDryTotals
	var dryCount [numTiers]int64
	var dryLooseBytes int64
	classifyLoose := func(sum [32]byte,size int64) {
		w, _ := tg.of(sum)''')
o='redundantLoose = append(redundantLoose, tieredChunk{compactCandidate{sum: sum, size: size}, w.t})'
assert q.count(o)==1
q=q.replace(o,'if !useTotals { '+o+' }')
o='pack[w.t] = append(pack[w.t], compactCandidate{sum: sum, size: size})'
assert q.count(o)==1
q=q.replace(o,'if useTotals {dryCount[w.t]++;dryLooseBytes+=size}else{'+o+'}')
o='res.LoosePackWarm, res.LoosePackCold = int64(len(pack[tierWarm])), int64(len(pack[tierCold]))'
assert q.count(o)==1
q=q.replace(o,'''if useTotals {
		for sum,size:=range loose {classifyLoose(sum,size)}
		res.LoosePackWarm,res.LoosePackCold=dryCount[tierWarm],dryCount[tierCold]
	}else{
		for _,sum:=range slices.SortedFunc(maps.Keys(loose),func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])}){classifyLoose(sum,loose[sum])}
		'''+o+'''
	}''')
o='	res.Steps = steps'
assert q.count(o)==1
q=q.replace(o,'''	if useTotals{
		res.BytesRead+=dryLooseBytes
		res.BytesWritten+=dryLooseBytes+(dryCount[tierWarm]+dryCount[tierCold])*s.newPackRecordBytes()
	}
'''+o)
p.write_text(s[:a]+q+s[b:])
