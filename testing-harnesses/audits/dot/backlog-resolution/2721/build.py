from pathlib import Path
import sys,difflib
base=Path(sys.argv[1]).read_text()
a='''\t\tif ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {
\t\t\tif p, pops := xdResidProgram(ops, at, size); p != nil {
\t\t\t\tif z := xdDeflate(p, 6); len(z) < len(best) {
\t\t\t\t\tmode, best, bestOps = xdModeResid|xdModeSplit|xdModeShift|xdModeDeflate, z, pops
\t\t\t\t}
\t\t\t}
\t\t}
'''
assert base.count(a)==1
b='\t\tif demote {\n'+ '\n'.join('\t'+line for line in a.replace('; demote && ops != nil','; ops != nil').splitlines())+'\n\t\t}\n'
out=base.replace(a,b)
Path('studies/2721/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
