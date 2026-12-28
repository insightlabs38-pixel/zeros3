from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+(d/'range.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('// readSelection directly visits only cells',part+'\n\n// readSelection directly visits only cells',1)
a=s.index('func (v *n5View) readSelection')
s=s[:a]+s[a:].replace('''b, sh, e := v.block(coord)''','''var b []byte
			var sh []int64
			var srcBase int64
			var e error
			if v.useRawRange(cnt, s.step) {
				b, sh, srcBase, e = v.n5RawRange(coord, at, cnt, s.step)
			} else {
				b, sh, e = v.block(coord)
			}''',1).replace('src *= unit','src = (src - srcBase) * unit',1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
