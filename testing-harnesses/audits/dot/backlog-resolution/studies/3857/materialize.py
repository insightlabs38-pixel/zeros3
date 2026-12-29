import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b,count=1):
 global s
 assert s.count(a)==count,(a,s.count(a));s=s.replace(a,b,count)
rep('\tnonemptyBase []uint16\n\tcard', '\tnonemptyBase []uint16\n\trelativeBase []uint32\n\tcard')
rep('''\tif width == 2 {
\t\tx.offsets16 = make([]uint16, slots)''','''\t// Every 64 retained offsets span at most 64 ordinary containers of
\t// 32 bytes each. A local delta therefore fits in uint16 even for a
\t// wide wire; retain one absolute base per 64 offsets when worthwhile.
\tif width == 4 && slots*2+((slots+63)/64)*4 < slots*4 {
\t\twidth = 2
\t\tx.relativeBase = make([]uint32, (slots+63)/64)
\t}
\tif width == 2 {
\t\tx.offsets16 = make([]uint16, slots)''')
for name in ('i','j','n'):
 needle='x.setOffset('+name+', at)';count=s.count(needle);assert count==(2 if name=='j' else 1)
 # Replace each exact call with a checked representation guard, preserving existing surrounding logic.
 s=s.replace(needle,'if !x.setOffset('+name+', at) {\n\t\t\t\treturn nil, fmt.Errorf("mumbling offset representation")\n\t\t\t}',count)
a=s.index('func (x *mumblingBitmapView) setOffset(');b=s.index('\n// The sparse directory',a)
new='''func (x *mumblingBitmapView) setOffset(i int, at int64) bool {
\tif at < 0 || at > math.MaxUint32 {
\t\treturn false
\t}
\tif x.relativeBase != nil {
\t\tg := i / 64
\t\tif i%64 == 0 {
\t\t\tx.relativeBase[g] = uint32(at)
\t\t}
\t\tat -= int64(x.relativeBase[g])
\t}
\tif x.offsets16 != nil {
\t\tif at < 0 || at > math.MaxUint16 {
\t\t\treturn false
\t\t}
\t\tx.offsets16[i] = uint16(at)
\t} else {
\t\tx.offsets32[i] = uint32(at)
\t}
\treturn true
}
func (x *mumblingBitmapView) offsetValue(i int) int64 {
\tif x.offsets16 != nil {
\t\tat := int64(x.offsets16[i])
\t\tif x.relativeBase != nil {
\t\t\tat += int64(x.relativeBase[i/64])
\t\t}
\t\treturn at
\t}
\treturn int64(x.offsets32[i])
}
'''
s=s[:a]+new+s[b:]
# Go-format only the modified local declaration region (same existing source style).
import subprocess
start=s.index('type mumblingBitmapView struct');end=s.index('\nfunc (x *mumblingBitmapView) container(',start)
part=s[start:end];formatted=subprocess.check_output(['gofmt'],input=('package main\n\n'+part+'\n').encode()).decode().split('package main\n\n',1)[1].rstrip('\n');s=s[:start]+formatted+'\n'+s[end:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
