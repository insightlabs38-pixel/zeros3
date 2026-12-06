from pathlib import Path
import sys
v4,out=map(Path,sys.argv[1:])
s=v4.read_text();s=s[s.index('func lr65CompileFlat('):]
s=s.replace('func lr65CompileFlat(f xdFrame, ops []xdOp, mode int)','func lr66CompileFlatDirect(f xdFrame, ops []xdOp, lite bool)')
s=s.replace('dense := func() lr65Plan { return &lr65Prog{inner: xdCompile(f, ops)} }','dense := func() lr65Plan { return lr65CompilePacked(f, ops) }')
s=s.replace('''	for _, o := range ops {
		for j, v := range o.res {''','''	for _, o := range ops {
		if lite {
			nz += len(o.res) - bytes.Count(o.res, []byte{0})
			continue
		}
		for j, v := range o.res {''',1)
s=s.replace('if n < best && (mode == lr65Adaptive || mode == k+1) {','if n < best && (!lite || k+1 != lr65Runs) {')
s=s.replace('''	p.inner = xdCompile(f, short)
	return p''','''	switch v := lr65CompilePacked(f, short).(type) {
	case *lr65Packed:
		p.packed = v
	case *lr65Prog:
		p.inner = v.inner
	}
	return p''')
assert 'xdCompile(f, short)' not in s and 'bytes.Count' in s
out.write_text('package main\n\nimport ("bytes"; "math/bits"; "unsafe")\n\n'+s)
