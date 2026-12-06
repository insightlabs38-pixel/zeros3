#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2] if len(sys.argv)>2 else 'carry'
assert mode in ('ordered','carry')
i=s.index('func checkPageRows159(')
j=s.index('\nfunc (g *nsGen) tables()',i)
f=s[i:j]
def change(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b)
change('key, prev := s.key[:0], s.prev[:0]','key := s.key[:0]')
change('rows, failed := 0, 0','rows, failed := 0, 0\n\tsep := -1')
a=f.index('\t\tif rows%nsRestartEvery')
z=f.index('\t\tif payloadErr != nil',a)
f=f[:a]+'''		restart := rows%nsRestartEvery == 0
		if restart {
			if r := rows / nsRestartEvery; r >= nr || p.restart(r) != pos {
				return 0, errNSCorrupt
			}
		}
		var value []byte
		var shared int
		pos, key, value, shared, e = rowOrdered99(p, pos, key, restart, rows > 0)
		if e != nil {
			return 0, e
		}
		sep = bytes.IndexByte(key, 0)
		if sep < 0 || (rows == 0 && !bytes.Equal(key, first)) {
			return 0, errNSCorrupt
		}
'''+f[z:]
if mode=='ordered':
 change('var shared int\n\t\tpos, key, value, shared, e','pos, key, value, _, e')
else:
 change('sep = bytes.IndexByte(key, 0)','''if sep < 0 || shared <= sep {
			if suffixSep := bytes.IndexByte(key[shared:],0); suffixSep >= 0 {
				sep = shared + suffixSep
			} else { sep=-1 }
		}''')
change('s.key, s.prev = key, prev','s.key = key')
change('bytes.Compare(prev, next)','bytes.Compare(key, next)')
a=s.index('func (p nsPage) row(pos')
z=s.index('\n// restartKey',a)
helper=s[a:z]
helper=helper.replace('func (p nsPage) row(pos int, key []byte) (next int, k, payload []byte, err error)', 'func rowOrdered99(p nsPage, pos int, key []byte, restart, compare bool) (next int, k, payload []byte, prefix int, err error)')
helper=helper.replace('nil, nil, errNSCorrupt','nil, nil, 0, errNSCorrupt')
helper=helper.replace('if n1 < 1 {','if n1 < 1 || (restart && shared != 0) {')
helper=helper.replace('k = append(key[:shared], b[hdr:hdr+int(unshared)]...)','''suffix := b[hdr:hdr+int(unshared)]
	if compare && bytes.Compare(key[shared:], suffix) >= 0 {
		return 0, nil, nil, 0, errNSCorrupt
	}
	k = append(key[:shared], suffix...)''')
helper=helper.replace(' : end], nil',' : end], int(shared), nil')
assert 'int(shared), nil' in helper
sys.stdout.write(s[:i]+helper+'\n'+f+s[j:])
