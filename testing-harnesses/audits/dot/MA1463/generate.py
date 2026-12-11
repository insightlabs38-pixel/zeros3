from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1460/src/zeros3.go').read_text().replace('ma1460','ma1463')
s=s.replace('if ma1463Mode&2!=0','if ma1463Mode==3')
a=s.index('func (m *servedManifest) chunkCount()')
b=s.index('// newServedManifest',a)
m=s[a:b]
q='func (m *servedManifest) chunkCount() int { return len(m.ends) }'
assert m.count(q)==1
m=m.replace(q,'''// The one-record binary path has already proved its length and may
// use the stored manifest total instead of a separately allocated end.
func (m *servedManifest) singleEndImplicit() bool {return len(m.ends)==0&&len(m.sums)==sha256.Size}
func (m *servedManifest) chunkCount() int {
 if m.singleEndImplicit(){return 1}
 return len(m.ends)
}''')
m=m.replace('return m.ends[i-1]','if m.singleEndImplicit(){ return m.man.TotalLength };return m.ends[i-1]',1)
m=m.replace('func (m *servedManifest) length(i int) int64 { return m.ends[i] - m.start(i) }','func (m *servedManifest) length(i int) int64 {if m.singleEndImplicit(){return m.man.TotalLength};return m.ends[i]-m.start(i)}')
m=m.replace('lo, hi := 0, len(m.ends)','if m.singleEndImplicit(){if off>=m.man.TotalLength{return 1};return 0};lo,hi:=0,len(m.ends)',1)
m=m.replace('make([]chunkRef, len(m.ends))','make([]chunkRef, m.chunkCount())').replace('n := int64(len(m.ends))','n := int64(m.chunkCount())')
s=s[:a]+m+s[b:]
a='''if n := len(m.ends); n > 0 {
		total = m.ends[n-1]
	}'''
assert s.count(a)==1
s=s.replace(a,'''if n := m.chunkCount(); n > 0 {
		total = m.start(n)
	}''')
a=s.index('var sm *servedManifest',s.index('func parseServedManifest'))
b=s.index('\n\t\tvar total int64',a)
s=s[:a]+'''if n==1&&ma1463Mode!=0&&data[3]=='4' {
            length:=int64(binary.LittleEndian.Uint32(rows[sha256.Size:]))
            if length!=man.TotalLength{return nil,fmt.Errorf("manifest %s: invalid single row length",id)}
            var sm *servedManifest
            if ma1463Mode==1{
                sm=&servedManifest{sums:make([]byte,sha256.Size)}
            }else{
                box:=new(struct{servedManifest; sumBytes [sha256.Size]byte})
                sm=&box.servedManifest
                sm.sums=box.sumBytes[:]
            }
            sm.man,sm.sha=man,sha
            copy(sm.sums,rows[:sha256.Size])
            return sm,sm.check()
        }
        sm:=&servedManifest{man:man,sha:sha,sums:make([]byte,n*sha256.Size),ends:make([]int64,n)}'''+s[b:]
(p/'src/zeros3.go').write_text(s)
src=(p.parent/'ma1460/src/ma1460_test.go').read_text().replace('1460','1463').replace('SignedCompactCacheMisses','SignedCompactImplicitEnd')
(p/'src/ma1463_test.go').write_text(src)
