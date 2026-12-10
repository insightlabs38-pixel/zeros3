from pathlib import Path
p=Path(__file__).resolve().parent
base=p.parent
s=(base/'ma999/src/zeros3.go').read_text()
a=s.index('func exeLoad(');b=s.index('type repExeDecoder',a)
r=s[a:b]
for old,new in [('mode == 1 || mode == 2 || mode == 3','mode == 1 || mode == 5 || mode == 6'),('ma997Build(ub, min(1, mode))','ma997Build(ub, mode)')]:
 assert r.count(old)==1,old
 r=r.replace(old,new)
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
s=(base/'ma997/src/ma997_test.go').read_text()
x='''if mode == 1 {
		d.rows = make([]ma997Row, (n*5+3)/4+1)'''
y='''if mode == 1 || mode == 5 || mode == 6 {
        slots:=(n*5+3)/4+1
        if mode==5{slots=(n*4+2)/3+1}
        if mode==6{slots=(n*3+1)/2+1}
		d.rows = make([]ma997Row, slots)'''
assert s.count(x)==1
(p/'src'/'ma997_test.go').write_text(s.replace(x,y))
s=(base/'ma999/src/ma999_test.go').read_text()
s=s.replace('TestMA999CompactResidency','TestMA1006CompactOccupancy').replace('[]int64{0, 1, 3, 8}','[]int64{0, 1, 5, 6, 8}')
s=s.replace('(arm==1||arm==3)','(arm==1||arm==5||arm==6)').replace('(arm == 1 || arm == 3)','(arm == 1 || arm == 5 || arm == 6)')
assert '[]int64{0, 1, 5, 6, 8}' in s
s=s.replace("ids := make(map[[32]byte]bool, count)","ids := make(map[[32]byte]bool,count)\n byFormat:=make(map[[32]byte]int,count)")
s=s.replace("ids[root.Rep] = true","ids[root.Rep]=true\n byFormat[root.Rep]=i%len(inputs)")
s=s.replace("for _, x := range rc.derived {","var compactByFormat [2]int\n for id, x := range rc.derived {")
s=s.replace("if unit.compact != nil {","if unit.compact!=nil {\n compactByFormat[byFormat[id]]++")
s=s.replace("rc.mu.Unlock()","rc.mu.Unlock()\n t.Logf(\"MA1006 admitted budget=%d round=%d arm=%d elf=%d pe=%d\",budget,round,arm,compactByFormat[0],compactByFormat[1])")
assert s.count("compactByFormat")==4
(p/'src'/'ma999_test.go').write_text(s)
