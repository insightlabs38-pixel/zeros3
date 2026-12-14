from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m='var ma3003Chosen atomic.Int64'
assert s.count(m)==1
s=s.replace(m,m+'\nvar ma3005BitSample atomic.Bool',1)
a=s.index('\t\t\tvar sample [512][32]byte')
b=s.index('\n\t\t\t\tma3003Chosen.Add(1)',a)
assert 'if len(slices.Compact(sample[:])) <= 384 {' in s[a:b]
s=s[:a]+'''			if ma3005UseMap(p.rows,ma3005BitSample.Load()) {'''+s[b:]
i=s.index('// writeBundleManifestRecords')
s=s[:i]+'''
func ma3005UseMap(rows []bundleChunkDesc, bitmap bool) bool {
	if !bitmap {
		var sample [512][32]byte
		for i:=range sample{sample[i]=rows[i*16].sha}
		slices.SortFunc(sample[:],func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
		return len(slices.Compact(sample[:]))<=384
	}
	var seen [2048]uint64
	repeats:=0
	for _,c:=range rows[:8192] {
		h:=binary.LittleEndian.Uint32(c.sha[:4])&131071
		word,mask:=h>>6,uint64(1)<<(h&63)
		if seen[word]&mask!=0 {
			repeats++
			if repeats>=2048{return true}
		}
		seen[word]|=mask
	}
	return false
}

'''+s[i:]
Path(sys.argv[2]).write_text(s)
