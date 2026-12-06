from pathlib import Path
import sys
src,out=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (v *repIXWindowView) ReadAt(');z=s.index('\n// Port source:',a)
f=s[a:z]
original='''func (v *repIXWindowView) ReadAt(b []byte, off int64) (int, error) {'''
assert f.startswith(original)
f=f.replace(original,'''// A cursor is used only by one private, ordered encode phase. Shared
// views remain immutable, and random/backward readers keep the original search.
type repDXMaskCursor struct {
	v *repIXWindowView
	patch int
}
func (c *repDXMaskCursor) ReadAt(b []byte, off int64)(int,error) {
	return c.v.repIXreadAt(b,off,c)
}
func (v *repIXWindowView) ReadAt(b []byte, off int64) (int, error) {
	return v.repIXreadAt(b,off,nil)
}
func (v *repIXWindowView) repIXreadAt(b []byte, off int64, c *repDXMaskCursor) (int, error) {''',1)
r='''j := sort.Search(len(v.patches), func(j int) bool { return v.patches[j].Off+int64(v.patches[j].Len) > file })'''
assert f.count(r)==1
f=f.replace(r,'''j := 0
		found := false
		if c != nil {
			j = c.patch
			if j == 0 || v.patches[j-1].Off+int64(v.patches[j-1].Len) <= file {
				for k:=0;k<32;k++ {
					if j==len(v.patches) || v.patches[j].Off+int64(v.patches[j].Len)>file {found=true;break}
					j++
				}
			}
		}
		if !found {
			j = sort.Search(len(v.patches), func(j int) bool { return v.patches[j].Off+int64(v.patches[j].Len) > file })
		}
		if c!=nil{c.patch=j}''')
s=s[:a]+f+s[z:]
a=s.index('func repDXEncodeAt(');z=s.index('\n// Port source:',a)
f=s[a:z]
mode='\n\tmode := ma106Mode'
assert f.count(mode)==1
anchor='\n\tst.Payload = int(payload.Size())'
f=f.replace(anchor,anchor+'''
	var recordReader io.ReaderAt=payload
	if mode=="cursor" || mode=="all" {
		recordReader=&repDXMaskCursor{v:payload}
	}''',1)
assert f.count('repIXFNVRange(payload,')==1
f=f.replace('repIXFNVRange(payload,','repIXFNVRange(recordReader,')
s=s[:a]+f+s[z:]
Path(out).write_text(s)
