from pathlib import Path
import sys,subprocess,difflib,re
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
# Refactor the original independent complete parser with identical checks.
a=s.index('func VerifyFileTreeRangeProof(');b=s.index('// FileTreeProofCache is',a);h=s[a:b]
i=h.index('\tout := make([]FileTreeProofResult')
parser=h[:i].replace('func VerifyFileTreeRangeProof(', 'func ftOpenRangeProof(',1).replace('([]FileTreeProofResult, error) {','(*ftRangeProof,error) {',1)+'return p,nil\n}\n\n'
signature=h[:h.index('\tprefix, e :=')]
api=signature+'p,e:=ftOpenRangeProof(tree,gen,commit,q,wire,maxWire,maxOutput);if e!=nil{return nil,e}\n'+h[i:]
s=s[:a]+api+'\n'+parser+s[b:]
# Exact closure validation without throwaway selected output. Do not change
# standalone proof producer here; same-slot scoped-cache successor only.
a=s.index('func (p *ftRangeProof) read(path string, off, n int64)');b=s.index('\nfunc (s *Store) ftOpenView(',a)
h=s[a:b]
h=h.replace('func (p *ftRangeProof) read(path string, off, n int64) ([]byte, bool, error) {','''func (p *ftRangeProof) read(path string,off,n int64)([]byte,bool,error){return p.selectRange(path,off,n,true)}
func (p *ftRangeProof) collect(path string,off,n int64)error{_,_,e:=p.selectRange(path,off,n,false);return e}
func (p *ftRangeProof) selectRange(path string,off,n int64,materialize bool)([]byte,bool,error){''')
assert h.count('b := make([]byte, n)')==1
h=h.replace('b := make([]byte, n)','var b []byte;if materialize{b=make([]byte,n)}')
h=h.replace('copy(b[lo-off:hi-off], x.data[at:at+hi-lo])','if at<0||at>int64(len(x.data))||hi-lo>int64(len(x.data))-at{return nil,false,fmt.Errorf("tree proof: inline slice")}\n if materialize{copy(b[lo-off:hi-off],x.data[at:at+hi-lo])}')
h=h.replace('copy(b[lo-off:hi-off], data[at:at+hi-lo])','if at<0||at>int64(len(data))||hi-lo>int64(len(data))-at{return nil,false,fmt.Errorf("tree proof: chunk slice")}\n if materialize{copy(b[lo-off:hi-off],data[at:at+hi-lo])}')
s=s[:a]+h+s[b:]
# Preserve the exact reference reconstruction helper; direct verification uses
# identical count/scope/root/ordering/bytes/digest checks with accounting only.
a=s.index('func ftProofDeltaEnvelope(');b=s.index('// EncodeFileTreeProofDelta',a);h=s[a:b]
signature=h.split('{',1)[0]
h=h.replace('func ftProofDeltaEnvelope(', 'func ftProofDeltaProcess(',1).replace('encode bool) ([]byte, *FileTreeProofCache, error) {','encode,materialize bool) ([]byte,*FileTreeProofCache,*ftRangeProof,error) {',1)
assert 'materialize bool)' in h
h=h.replace('return nil, nil,','return nil,nil,nil,')
h=h.replace('var out []byte','var out []byte;var outLen int64')
h=h.replace('dstLimit-int64(len(out))','dstLimit-outLen')
assert 'out = append(out, b...)' in h
h=h.replace('out = append(out, b...)','outLen+=int64(len(b));if materialize{out=append(out,b...)}')
needle='\tif e = appendNum(n); e != nil {'
i=h.index(needle)
h=h[:i]+'var proof *ftRangeProof;if !encode{proof=&ftRangeProof{root:root,pieces:map[[32]byte][]byte{},nodes:map[[32]byte]*ftNode{}}}\n'+h[i:]
needle='\t\t\tif e = appendBytes(data); e != nil {'
# This exact indentation occurs only receiver output (encoder branch has deeper indent).
h,n=re.subn(r'(?m)^'+re.escape(needle),lambda m:'proof.pieces[id]=data\n'+m.group(0),h);assert n==1
h=h.replace('return out, next, nil','return out,next,proof,nil')
wrapper=signature+'{out,next,_,e:=ftProofDeltaProcess(c,q,input,maxExpanded,maxDelta,maxOutput,encode,true);return out,next,e}\n\n'
s=s[:a]+wrapper+h+s[b:]
a=s.index('func EncodeFileTreeProofDelta(');b=s.index('// VerifyFileTreeProofDelta',a);h=s[a:b]
needle='if c == nil {'
h=h.replace(needle,'if c == nil || maxDelta < 8 || maxDelta > int64(math.MaxInt) {',1)
needle='if _, e := VerifyFileTreeRangeProof(c.tree, c.gen, c.commit, q, raw, maxExpanded, maxOutput); e != nil {\n\t\treturn nil, nil, e\n\t}'
assert needle in h
h=h.replace(needle,'p,e:=ftOpenRangeProof(c.tree,c.gen,c.commit,q,raw,maxExpanded,maxOutput);if e!=nil{return nil,nil,e};for _,r:=range q{if e=p.collect(r.Path,r.Off,r.Len);e!=nil{return nil,nil,e}}')
s=s[:a]+h+s[b:]
a=s.index('func VerifyFileTreeProofDelta(');b=s.index('\ntype ftRangeProof struct',a);h=s[a:b]
needle='raw, next, e := ftProofDeltaEnvelope(c, q, delta, maxExpanded, maxDelta, maxOutput, false)'
assert needle in h
h=h.replace(needle,'_,next,p,e:=ftProofDeltaProcess(c,q,delta,maxExpanded,maxDelta,maxOutput,false,false)')
needle='values, e := VerifyFileTreeRangeProof(c.tree, c.gen, c.commit, q, raw, maxExpanded, maxOutput)\n\tif e != nil {\n\t\treturn nil, nil, e\n\t}'
assert needle in h
h=h.replace(needle,'values:=make([]FileTreeProofResult,0,len(q));for _,r:=range q{data,found,e:=p.read(r.Path,r.Off,r.Len);if e!=nil{return nil,nil,e};values=append(values,FileTreeProofResult{found,data})}')
s=s[:a]+h+s[b:]
a=s.index('// FileTreeProofRange is an ordered');b=s.index('func (s *Store) ftOpenView(',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
