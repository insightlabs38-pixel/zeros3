from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
p=s.index('func (r *locRun) readRow(')
q=s.index('\n}\n',p)+3
f=s[p:q]
g=f.replace('func (r *locRun) readRow(i uint32, rec *locRec) error {\n\tvar row [locRunRow]byte','''func (r *locRun) readSingletonRow(i uint32,rec *locRec,row *[locRunRow]byte) error {''')
assert g!=f
s=s[:q]+'\n\n'+g+s[q:]
p=s.index('// runCursor streams')
s=s[:p]+"""// oneRunRow uses the one candidate that spanN already identified. The
// general point and multi-candidate scanners are unchanged.
func (st *packState) oneRunRow(lv *locRunLevel,key *[32]byte,i uint32,scratch *[locRunRow]byte)*locRec {
	if fb:=lv.fallback.Load();fb!=nil {return st.find(fb,key)}
	var v locRec
	if e:=lv.run.readSingletonRow(i,&v,scratch);e!=nil{return st.find(lv.rebuild(e),key)}
	if v.sum!=*key || !lv.rebind(&v) || !st.recLive(&v){return nil}
	result:=v
	return &result
}

"""+s[p:]
p=s.index('func (st *packState) bestMany(')
q=s.index('\n}\n',p)+3
f=s[p:q]
assert f.count('var got [locBatch]*locRec')==1
f=f.replace('var got [locBatch]*locRec','var got [locBatch]*locRec\n\tvar scratch *[locRunRow]byte\n\tseenSingle:=false')
o='''					if r := st.runFind(ix.run, keys[q]); r != nil {'''
n='''					var r *locRec
					if spans && end[q]-lo[q]==1 {
						if seenSingle {
							if scratch==nil {scratch=new([locRunRow]byte)}
							r=st.oneRunRow(ix.run,keys[q],lo[q],scratch)
						}else{
							seenSingle=true
							r=st.runFind(ix.run,keys[q])
						}
					}else{
						r=st.runFind(ix.run,keys[q])
					}
					if r!=nil {'''
assert f.count(o)==1
Path(dst).write_text(s[:p]+f.replace(o,n)+s[q:])
