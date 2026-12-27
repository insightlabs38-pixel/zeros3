from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();o=s
def rep(a,b):
 global o
 assert o.count(a)==1,(a,o.count(a));o=o.replace(a,b,1)
rep('type repDXwalkSource struct {','type repDXwalkSource struct {\n private []byte // explicitly owned materialized decoder buffer; never set by ordinary ReaderAt')
a='func (s *repDXwalkSource) span(off, n int64) []byte {';i=o.index(a);j=o.index('// Port source: zeros3-z3/dexz3/source.go\nfunc (s *repDXwalkSource) read',i);old=o[i:j];new=old.replace('if n == 0 {\n\t\treturn nil\n\t}','if n == 0 {\n return nil\n }\n if s.private!=nil{return s.private[off:off+n:off+n]}',1);o=o[:i]+new+o[j:]
a='source := &repDXwalkSource{r: r, size: f.Size, lo: -1}\n\tk := &repDXwalker'
rep(a,'source:=&repDXwalkSource{r:r,size:f.Size,lo:-1}\nreturn repDXwalkAtSource(f,source,o,visit,metadata)\n}\nfunc repDXwalkAtPrivate(f *repDXFile,buf []byte,o repDXWalkOpts,visit func(repDXSlot)error,metadata bool)(*repDXWalked,error){if int64(len(buf))!=f.Size{return nil,repDXbad("private walk source size")};return repDXwalkAtSource(f,repDXprivateSource(buf),o,visit,metadata)}\nfunc repDXprivateSource(buf []byte)*repDXwalkSource{return &repDXwalkSource{r:bytes.NewReader(buf),size:int64(len(buf)),lo:-1,private:buf}}\nfunc repDXwalkAtSource(f *repDXFile,source *repDXwalkSource,o repDXWalkOpts,visit func(repDXSlot)error,metadata bool)(*repDXWalked,error){\nk:=&repDXwalker')
rep('params := &repDXwalkSource{r: data.r, size: data.size, lo: -1}','params := &repDXwalkSource{r:data.r,size:data.size,lo:-1,private:data.private}')
i=o.index('func repDXDecodeFrom(');j=o.index('// Port source: zeros3-z3/dexz3/rep.go\n// putSlot',i);q=o[i:j]
q=q.replace('repDXWalkAtVisit(f, bytes.NewReader(buf), repDXWalkOpts{Masked: true, Offsets: true, Debug: true}, func(repDXSlot) error { slotCount++; return nil })','repDXwalkAtPrivate(f,buf,repDXWalkOpts{Masked:true,Offsets:true,Debug:true},func(repDXSlot)error{slotCount++;return nil},true)')
q=q.replace('repDXwalkAtVisit(f, bytes.NewReader(buf),','repDXwalkAtPrivate(f,buf,')
q=q.replace('&repDXwalkSource{r: bytes.NewReader(buf), size: size, lo: -1}','repDXprivateSource(buf)')
o=o[:i]+q+o[j:]
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
a=s.index('func repDXDecodeFrom(');b=s.index('// Port source: zeros3-z3/dexz3/rep.go\n// putSlot',a)
(d/'stock-oracle.txt').write_text(s[a:b].replace('func repDXDecodeFrom(', 'func repDXDecodeStock2031(',1))
(d/'span-oracle.txt').write_text(old.replace(' span(', ' spanStock2031(',1))
