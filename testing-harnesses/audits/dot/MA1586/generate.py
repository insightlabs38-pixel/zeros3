from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func journalBlockHashesN(')
b=s.index('// journalLastCRC',a)
cand=(r.parent/'ma1583'/'src'/'zeros3.go').read_text()
c=cand.index('func ma1583Lean(')
d=cand.index('// journalLastCRC',c)
s=s[:a]+cand[c:d].replace('func ma1583Lean(','func journalBlockHashesN(',1)+s[b:]
a=s.index('func readJournalCursorJ1(')
b=s.index('func journalCursorDigest(',a)
t=s[a:b]
t='var ma1586On bool\nvar ma1586Taken int\n'+t
x='''	if st := log.st.Load(); st != nil {'''
assert t.count(x)==1
t=t.replace(x,'''	st:=log.st.Load()
	if st != nil {''')
x='''	blocks, err := journalBlockHashesN(log, end, journalCursorBlock, prior, priorTo)
	if err != nil {'''
assert t.count(x)==1
y='''	var blocks,tapped [][32]byte
	// Audit shadow: only a shared, incomplete final block that starts
	// after any sealed history; all prior-cursor checks stay below.
	if ma1586On && previous!=nil && previous.Format=="j1" && previous.Block==journalCursorBlock &&
	   previous.Offset>0 && previous.Offset<end && previous.Offset%journalCursorBlock!=0 &&
	   previous.Offset/journalCursorBlock==(end-1)/journalCursorBlock &&
	   (st==nil || previous.Offset/journalCursorBlock*journalCursorBlock>=st.desc.End) {
		k:=previous.Offset/journalCursorBlock*journalCursorBlock
		if blocks,err=journalBlockHashesN(log,k,journalCursorBlock,prior,priorTo);err==nil{
			blocks,tapped,err=ma1584Both(log,end,previous.Offset,journalCursorBlock,blocks)
		}
		ma1586Taken++
	} else {
		blocks,err=journalBlockHashesN(log,end,journalCursorBlock,prior,priorTo)
	}
	if err != nil {'''
t=t.replace(x,y)
x='''	pblocks, err := journalBlockHashesN(log, previous.Offset, previous.Block, reuse, previous.Offset/previous.Block*previous.Block)
	if err != nil {
		return out, err
	}'''
assert t.count(x)==1
y='''	pblocks:=tapped
	if pblocks==nil {
		pblocks,err=journalBlockHashesN(log,previous.Offset,previous.Block,reuse,previous.Offset/previous.Block*previous.Block)
		if err!=nil{return out,err}
	}'''
t=t.replace(x,y)
p.write_text(s[:a]+t+s[b:])
p=r.parent/'ma1584'/'ma1584_test.go'
m=p.read_text()
frag=m[m.index('func ma1584Both('):m.index('type ma1584Reader')]
(r/'src'/'ma1586_generated.go').write_text('package main\nimport("io";"crypto/sha256")\n'+frag)
