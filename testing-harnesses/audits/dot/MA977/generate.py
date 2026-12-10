from pathlib import Path
import shutil,subprocess
p=Path(__file__).resolve().parent
root=p.parent
q=(p/'src'/'bench_test.go').read_text()
for arm in ['base','candidate']:
    g=p/arm/'zeros3.go'
    shutil.copyfile(root/'ma879/pristine/zeros3.go',g)
    if arm=='candidate':
        subprocess.run(['patch','--batch','--fuzz=0','-s','-d',str(p/arm),'-p1'],input=(root/'ma973/df64-zip-optional-stack.patch').read_text(),text=True,check=True)
    s=g.read_text()
    anchor='''func (f *packFile) ReadAt(p []byte, off int64) (int, error) {
	if f.body == nil {
		return f.File.ReadAt(p, off)
	}
'''
    assert s.count(anchor)==1
    s=s.replace(anchor,'''func (f *packFile) ReadAt(p []byte, off int64)(int,error){
 if f.body==nil {
  n,e:=f.File.ReadAt(p,off)
  ma977PackCalls.Add(1);ma977PackBytes.Add(int64(n))
  return n,e
 }
''')
    g.write_text(s)
    (p/arm/'ma977_test.go').write_text(q)
