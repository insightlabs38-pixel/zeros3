from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('func (t *nsTable) readPage(i int, buf []byte) ([]byte, error) {','''func (t *nsTable) readPage(i int, buf []byte) ([]byte, error) {
	return t.readPageVisit(i,buf,nil)
}

type nsRowVisit func(sep int, key,payload []byte)

func (t *nsTable) readPageVisit(i int,buf []byte,visit nsRowVisit)([]byte,error){''')
rep('if err := nsValidatePage(buf, t.firstKey(i), next); err != nil {','if err := nsValidatePageVisit(buf, t.firstKey(i), next, visit); err != nil {')
rep('''func (g *nsGen) check() error {''','''var ma1640Experiment int

func (g *nsGen) check() error {''')
rep('''				if buf, err = j.t.readPage(j.i, buf); err == nil {
					n, err = nsCheckRows(buf, j.t.hist, g.strs, &scratch, buckets[w])
				}''','''				if ma1640Experiment != 0 {
					buf,n,err=nsReadValidateRows(j.t,j.i,buf,&scratch,buckets[w],ma1640Experiment==2)
				} else if buf, err = j.t.readPage(j.i, buf); err == nil {
					n, err = nsCheckRows(buf, j.t.hist, g.strs, &scratch, buckets[w])
				}''')
a=s.index('// nsPage is a parsed page')
s=s[:a]+'''// Run the same payload decoder exactly once on each structurally checked
// row. Keep structural errors first (the old readPage ran before validation
// of any payload), and never keep an invalid page.
func nsReadValidateRows(t *nsTable, i int, buf []byte, scratch *[]byte, buckets map[string]int, group bool) ([]byte,int,error) {
	var payloadError error
	rows, pending := 0,0
	var current string
	visit:=func(sep int,key,payload []byte){
		if payloadError!=nil {return}
		if t.hist {
			*scratch,payloadError=historyRoots(payload,*scratch,t.g.strs,func([]byte,[32]byte){})
		} else {
			*scratch,_,payloadError=objectRoot(payload,(*scratch)[:0],t.g.strs)
			if !group {
				buckets[string(key[:sep])]++
			}else if pending!=0&&sep==len(current)&&bytes.HasPrefix(key,[]byte(current)){
				pending++
			}else{
				if pending!=0 {buckets[current]+=pending}
				current=string(key[:sep]);pending=1
			}
		}
		if payloadError==nil{rows++}
	}
	b,structuralError:=t.readPageVisit(i,buf,visit)
	if structuralError!=nil{return nil,0,structuralError}
	if pending!=0{buckets[current]+=pending}
	return b,rows,payloadError
}

'''+s[a:]
rep('func nsValidatePage(b, first, next []byte) error {','''func nsValidatePage(b, first, next []byte) error {
	return nsValidatePageVisit(b,first,next,nil)
}
func nsValidatePageVisit(b, first, next []byte, visit nsRowVisit)error {''')
a=s.index('func nsValidatePageVisit(');b=s.index('\nfunc (p nsPage) restart(',a)
q=s[a:b].replace('var key, prev []byte','var key, prev, payload []byte').replace('pos, key, _, err = p.row','pos, key, payload, err = p.row')
q=q.replace('if bytes.IndexByte(key, 0) < 0 ||','sep:=bytes.IndexByte(key,0)\n\t\tif sep < 0 ||')
q=q.replace('\t\tprev = append(prev[:0], key...)','\t\tprev = append(prev[:0], key...)\n\t\tif visit!=nil {visit(sep,key,payload)}')
s=s[:a]+q+s[b:];p.write_text(s)
