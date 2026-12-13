from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
p=s.index('func (r *locRun) readRow(')
q=s.index('\n}\n',p)+3
f=s[p:q]
g=f.replace('func (r *locRun) readRow(i uint32, rec *locRec) error {\n\tvar row [locRunRow]byte','''func (r *locRun) readLookupRow(i uint32,rec *locRec,row *[locRunRow]byte) error{
	if row==nil {return r.readRow(i,rec)}''')
assert g!=f
s=s[:q]+'\n\n'+g+s[q:]
p=s.index('func (lv *locRunLevel) rows(')
q=s.index('\n}\n',p)+3
f=s[p:q]
head='func (lv *locRunLevel) rows(sum *[32]byte, dst []locRec) ([]locRec, *locIndex) {'
f=f.replace(head,head+'''
	return lv.rowsWithScratch(sum,dst,nil)
}

func (lv *locRunLevel) rowsWithScratch(sum *[32]byte,dst []locRec,scratch *[locRunRow]byte)([]locRec,*locIndex){''')
assert f.count('lv.run.readRow(')==2
f=f.replace('lv.run.readRow(m, &rec)','lv.run.readLookupRow(m, &rec,scratch)').replace('lv.run.readRow(i, &rec)','lv.run.readLookupRow(i, &rec,scratch)')
s=s[:p]+f+s[q:]
p=s.index('func (st *packState) runFind(')
q=s.index('\n}\n',p)+3
f=s[p:q]
g=f.replace('func (st *packState) runFind(lv *locRunLevel, sum *[32]byte)', 'func (st *packState) runFindScratch(lv *locRunLevel,sum *[32]byte,scratch *[locRunRow]byte)').replace('lv.rows(sum, buf[:0])','lv.rowsWithScratch(sum,buf[:0],scratch)')
assert f!=g
s=s[:q]+'\n\nvar ma2807Scratch=os.Getenv("MA2807_ROW")=="scratch"\n\n'+g+s[q:]
p=s.index('func (st *packState) bestMany(')
q=s.index('\n}\n',p)+3
f=s[p:q]
assert f.count('var got [locBatch]*locRec')==1
f=f.replace('var got [locBatch]*locRec','var got [locBatch]*locRec\n\tvar scratch *[locRunRow]byte')
o='''					if r := st.runFind(ix.run, keys[q]); r != nil {'''
n='''					var r *locRec
					if ma2807Scratch && spans {
						if scratch==nil {scratch=new([locRunRow]byte)}
						r=st.runFindScratch(ix.run,keys[q],scratch)
					}else{
						r=st.runFind(ix.run,keys[q])
					}
					if r!=nil {'''
assert f.count(o)==1
s=s[:p]+f.replace(o,n)+s[q:]
Path(dst).write_text(s)
