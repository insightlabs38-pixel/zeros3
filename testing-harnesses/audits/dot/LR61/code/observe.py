from pathlib import Path
import sys
s = Path(sys.argv[1]).read_text()
a='''		b := sr[repDXspaceOf(sp)]
		for i := range slots {'''
assert s.count(a)==1
b='''		b := sr[repDXspaceOf(sp)]
		if lr61Observe != nil {
			lr61Observe(sp, pi[sp], b)
		}
		for i := range slots {'''
Path(sys.argv[2]).write_text(s.replace(a,b)+'''
// Research capture, never included in the production patch.
var lr61Observe func(repDXSpace, *repIXPrefixIndex, []byte)
''')
