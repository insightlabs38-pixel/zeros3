#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func lzrcDecode(')
b=s.index('\n// ---- range encoder',a)
code=s[a:b]
def sub(x,y):
    global code
    assert code.count(x)==1,x
    code=code.replace(x,y)
sub('func lzrcDecode(win []byte, start int, src []byte, m *lzrcModel) error {',
    'func lzrcVirtual158(dst, dictionary, src []byte, m *lzrcModel) error {\n\tstart := len(dictionary)')
sub('pos, end := start, len(win)', 'pos, end := start, start+len(dst)')
sub('prev = uint32(win[pos-1])','prev = uint32(lzrcHistory158(dictionary,dst,pos-1))')
sub('mb := uint32(win[pos-int(reps[0])])','mb := uint32(lzrcHistory158(dictionary,dst,pos-int(reps[0])))')
sub('win[pos] = byte(sym)','dst[pos-start] = byte(sym)')
sub('win[pos] = win[pos-int(reps[0])]','dst[pos-start] = lzrcHistory158(dictionary,dst,pos-int(reps[0]))')
sub('''if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}''',
    'lzrcVirtualCopy158(dictionary,dst,pos-start,dist,int(n))')
assert 'win[' not in code
impl='''func lzrcHistory158(d, out []byte, off int) byte {
	if off < len(d) {return d[off]}
	return out[off-len(d)]
}
func lzrcVirtualCopy158(d,out []byte, pos,dist,n int) {
	// First consume the section of the match lying in immutable history.
	// The remaining source is in output and can overlap as it grows.
	if pos<dist {
		start:=len(d)+pos-dist
		take:=min(n,dist-pos)
		copy(out[pos:pos+take], d[start:start+take])
		pos+=take
		n-=take
	}
	if n==0{return}
	if dist>=n {copy(out[pos:pos+n],out[pos-dist:]);return}
	for i:=range n{out[pos+i]=out[pos-dist+i]}
}
'''
print('package main\n'+impl+code)
