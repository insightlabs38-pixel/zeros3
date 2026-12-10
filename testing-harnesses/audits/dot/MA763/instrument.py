from pathlib import Path
s=Path("ma762/source/zeros3.go").read_text().replace("ma762","ma763")
a=s.index("type ma763Value")
b=s.index("func walkMetadataTree",a)
p=s[a:b]
pin="rows  []metadataPageEntry"
assert p.count(pin)==1
p=p.replace(pin,pin+"\n cost,epoch int")
pin="mode, bytes, hits, decoded int"
assert p.count(pin)==1
p=p.replace(pin,"mode,bytes,hits,decoded,epoch int")
pin="\t\tm.hits++\n"
assert p.count(pin)==1
p=p.replace(pin,pin+"\t\tif m.mode==3 {v.epoch=m.epoch;m.values[sum]=v}\n")
pin="if size <= ma763Budget-m.bytes"
assert p.count(pin)==1
p=p.replace(pin,"budget:=ma763Budget\n if m.mode==3 {budget=1<<20}\n if size<=budget-m.bytes")
pin="ma763Value{level: level, rows: rows}"
assert p.count(pin)==1
p=p.replace(pin,"ma763Value{level:level,rows:rows,cost:size,epoch:m.epoch}")
p+='''func(m *ma763Memo) advance(){
	if m==nil||m.mode!=3{return}
	m.epoch++
	for sum,v:=range m.values{
		if v.epoch+1<m.epoch{
			delete(m.values,sum)
			m.bytes-=v.cost
		}
	}
}

'''
s=s[:a]+p+s[b:]
a=s.index("func (s *Store) scanSnapshotsWithPages")
b=s.index("type snapshotPagesGCReport",a)
p=s[a:b]
pin="if ma763Mode&2 != 0 && len(ents) > 1 {"
assert p.count(pin)==1
p=p.replace(pin,"if ma763Mode&6!=0&&len(ents)>1{")
pin="ma763Memo{mode: 2, values: map[[32]byte]ma763Value{}, seen: map[[32]byte]bool{}}"
assert p.count(pin)==1
p=p.replace(pin,pin+"\n\t if ma763Mode&4!=0 {memo.mode=3}")
pin="d, _, derr := s.decodeStoredSnapshotMode(data, notePage, false, memo)"
assert p.count(pin)==1
p=p.replace(pin,"if bytes.HasPrefix(data,[]byte(snapshotPagesMagic)){memo.advance()}\n\t"+pin)
s=s[:a]+p+s[b:]
Path("ma763/source/zeros3.go").write_text(s)
x=Path("ma762/source/ma762_test.go").read_text().replace("ma762","ma763").replace("MA762","MA763")
x=x.replace("base := verify(0)","base := verify(1)").replace("for arm := 1; arm < 4; arm++","for _,arm:=range []int{3,5}").replace("for slot := range 4 {","for slot:=range 3 {").replace("arm := (round + slot) % 4","arm:=[]int{1,3,5}[(round+slot)%3]")
assert "arm:=[]int{1,3,5}" in x
Path("ma763/source/ma763_test.go").write_text(x)
