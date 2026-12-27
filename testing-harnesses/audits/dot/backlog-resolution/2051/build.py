from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();p=s
a='func (rc *sqliteRecipe) pageSlice(c *repCall, e sqliteEntry, idx, lo, hi int64) ([]byte, error) {\n\tbody, err := c.getAny(e.id)'
assert p.count(a)==1
b='''// sqliteRangePage borrows only an already verified, request-owned direct
// stored component for the immediate range writer. Virtual, repair, planning
// and generic sources retain the ordinary owned-read path.
func(c *repCall)sqliteRangePage(id [32]byte)([]byte,error){
 src,ok:=c.env.Src.(*storeRepSource)
 if !ok||src.missing!=nil||src.mem!=nil||id==repEmptySHA||src.desc(id)!=nil{return c.getAny(id)}
 size,err:=src.Size(id)
 if err!=nil{return nil,err}
 if size<0{return nil,fmt.Errorf("%w: %x is %d bytes, recipe says %d",errRepMismatch,id[:6],size,-1)}
 if cap:=c.env.Limits.norm().MaxWhole;size>cap{return nil,fmt.Errorf("%w: %x is %d bytes (cap %d)",errRepLimit,id[:6],size,cap)}
 if size==0{return c.getAny(id)}
 src.mu.Lock()
 defer src.mu.Unlock()
 data,err:=src.chunk(id,-1)
 if err!=nil{return nil,fmt.Errorf("representation: reading %x: %w",id[:6],err)}
 if int64(len(data))<size{return nil,fmt.Errorf("%w: %x returned %d of %d bytes at %d",errRepShort,id[:6],len(data),size,0)}
 return data[:size:size],nil
}
func (rc *sqliteRecipe) pageSlice(c *repCall,e sqliteEntry,idx,lo,hi int64)([]byte,error){ return rc.pageSliceAs(c,e,idx,lo,hi,false) }
func (rc *sqliteRecipe) pageSliceAs(c *repCall, e sqliteEntry, idx, lo, hi int64, borrow bool) ([]byte, error) {
 var body []byte;var err error
 if borrow{body,err=c.sqliteRangePage(e.id)}else{body,err=c.getAny(e.id)}'''
p=p.replace(a,b,1)
a='rc.pageSlice(c, ents[pg-start], pg, lo, hi)';assert p.count(a)==1;p=p.replace(a,'rc.pageSliceAs(c, ents[pg-start], pg, lo, hi,true)',1)
p=subprocess.run(['gofmt'],input=p,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),p.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
i=s.index('func sqliteReadRange(');j=s.index('// encodeSQLite analyses',i)
old=s[i:j].replace('func sqliteReadRange(', 'func sqliteReadRangeStock2051(',1)
(d/'stock-oracle.txt').write_text(old)
