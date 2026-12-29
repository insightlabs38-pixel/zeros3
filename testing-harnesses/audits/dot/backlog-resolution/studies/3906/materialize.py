from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
# Exactly two producer calls in single and group staging; verifier remains materialized.
x='if _, _, e = p.read(r.Path, r.Off, r.Len); e != nil {'
# Match actual accepted gofmt source, not guessed assignment form.
for pat,repl in [('if _, _, e = p.read(r.Path, r.Off, r.Len); e != nil {','if e = p.collect(r.Path,r.Off,r.Len); e != nil {'),('if _, _, e := p.read(r.Path, r.Off, r.Len); e != nil {','if e:=p.collect(r.Path,r.Off,r.Len);e!=nil{')]:
 if pat in s:s=s.replace(pat,repl)
assert s.count('p.collect(r.Path')==2
a=s.index('func (p *ftRangeProof) read(path string, off, n int64)');b=s.index('\nfunc (s *Store) ftOpenView(',a)
h=s[a:b]
h=h.replace('func (p *ftRangeProof) read(path string, off, n int64) ([]byte, bool, error) {','''func (p *ftRangeProof) read(path string,off,n int64)([]byte,bool,error){return p.selectRange(path,off,n,true)}
func (p *ftRangeProof) collect(path string,off,n int64)error{_,_,e:=p.selectRange(path,off,n,false);return e}
// Proof construction needs all exact authenticated source pieces, not a
// throwaway materialization of the selected output. The verifier still
// reconstructs output bytes with the same extent checks and ordered scope.
func (p *ftRangeProof) selectRange(path string,off,n int64,materialize bool)([]byte,bool,error){''')
assert h.count('b := make([]byte, n)')==1
h=h.replace('b := make([]byte, n)','var b []byte;if materialize{b=make([]byte,n)}')
h=h.replace('copy(b[lo-off:hi-off], x.data[at:at+hi-lo])','if at<0||at>int64(len(x.data))||hi-lo>int64(len(x.data))-at{return nil,false,fmt.Errorf("tree proof: inline slice")}\n if materialize{copy(b[lo-off:hi-off],x.data[at:at+hi-lo])}')
h=h.replace('copy(b[lo-off:hi-off], data[at:at+hi-lo])','if at<0||at>int64(len(data))||hi-lo>int64(len(data))-at{return nil,false,fmt.Errorf("tree proof: chunk slice")}\n if materialize{copy(b[lo-off:hi-off],data[at:at+hi-lo])}')
s=s[:a]+h+s[b:]
a=s.index('// FileTreeProofRange is an ordered');b=s.index('func (s *Store) ftOpenView(',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
