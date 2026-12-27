from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent
s=Path('/tmp/zs-base215/zeros3.go').read_text()
p=s
def rep(a,b):
 global p
 assert p.count(a)==1,a[:80]
 p=p.replace(a,b,1)
rep('type repIXClassIndex struct {\n\tunique      bool','type repIXClassIndex struct {\n\tdense bool // ordered exact ordinal handles 0..N-1\n\tunique      bool')
rep('func repIXNewClassIndex(handles []int, ids []repIXIdentity, k0 int) *repIXClassIndex {\n\tc := &repIXClassIndex{}','''func repIXNewClassIndex(handles []int, ids []repIXIdentity, k0 int) *repIXClassIndex {
 return repIXNewClassIndexMode(handles,ids,k0,false)
}
// Call with dense=true only for the DEX-owned exact ordinal sequence.
func repIXNewClassIndexMode(handles []int, ids []repIXIdentity, k0 int,dense bool) *repIXClassIndex {
 c := &repIXClassIndex{dense:dense}''')
rep('if unique == len(ids) {\n\t\tslices.SortFunc(order,','''if unique == len(ids) {
        if dense {
            c.unique=true
            c.pi=repIXNewPrefixIndex(append([]repIXIdentity(nil),ids...),k0)
            return c
        }
        slices.SortFunc(order,''')
rep('c.starts[len(groups)] = uint32(len(c.members))\n\t// Stable ordering','''c.starts[len(groups)] = uint32(len(c.members))
    if dense {
        // c.handles[i] was assigned at its original dense ordinal above.
        c.pi=repIXNewPrefixIndex(cls,k0)
        return c
    }
    // Stable ordering''')
rep('func (c *repIXClassIndex) Put(dst []byte, h int) ([]byte, error) {\n\tif c.unique {','''func (c *repIXClassIndex) Put(dst []byte, h int) ([]byte, error) {
    if c.dense && c.unique {
        if h<0 || h>=len(c.pi.ids){return dst,repIXbad("handle %d is not in the table",h)}
        return c.pi.Put(dst,uint32(h))
    }
    if c.unique {''')
# inspect pi actual fields before replacing bounds
rep('j := sort.Search(len(c.handles), func(i int) bool { return c.handles[i].h >= h })\n\tif j == len(c.handles) || c.handles[j].h != h {','''j:=h
    if !c.dense { j=sort.Search(len(c.handles), func(i int) bool {return c.handles[i].h>=h}) }
    if j<0 || j>=len(c.handles) || c.handles[j].h!=h {''')
rep('if c.unique {\n\t\treturn c.members[n], rest, nil\n\t}', '''if c.unique {
        if c.dense {return int(n),rest,nil}
        return c.members[n],rest,nil
    }''')
rep('tb.cls = repIXNewClassIndex(hs, ids, k0)','tb.cls = repIXNewClassIndexMode(hs,ids,k0,true)')
p=subprocess.run(['gofmt'],input=p,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),p.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
def between(a,b):
 i=s.index(a); j=s.index(b,i); return s[i:j]
old=between('func repDXnewOffCoderAt(','// Port source: zeros3-z3/dexz3/offset_at.go')
old=old.replace('func repDXnewOffCoderAt(', 'func repDXnewOffCoderStock2038(',1)
enc=between('func repDXEncodeAt(','// Port source: zeros3-z3/dexz3/stream.go\nfunc repDXmanagedGeometry').replace('func repDXEncodeAt(', 'func repDXEncodeStock2038(',1).replace('repDXnewOffCoderAt(', 'repDXnewOffCoderStock2038(')
(d/'stock-oracle.txt').write_text(old+enc)
