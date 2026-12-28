from pathlib import Path
import subprocess,tempfile,difflib,sys
base=Path(sys.argv[1]).read_text()
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780') as d:
 p=Path(d)/'zeros3.go';p.write_text(base)
 subprocess.run(['patch','--fuzz=0','-p1','-i',str(Path('studies/2736/native.patch').resolve())],cwd=d,check=True)
 s=p.read_text()
a='''\tif length < 2 || length > optModelHeaderMax || length > uint64(*budget) || length > uint64(man.TotalLength-8) {
\t\treturn zero, false
\t}
\t*budget -= int64(length)
'''
b='''\tif length < 2 || length > optModelHeaderMax || *budget < 8 || length > uint64(*budget-8) || length > uint64(man.TotalLength-8) {
\t\treturn zero, false
\t}
\t*budget -= int64(length) + 8 // parser reads the prefix again
'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tbudget := int64(optModelHeaderBudget)
\tprobes := 0
'''
b='''\tbudget := int64(optModelHeaderBudget)
\tif pol.WorkBudget > 0 {
\t\tbudget = min(budget, max(0, pol.WorkBudget-g.work))
\t}
\tinitialBudget := budget
\tdefer func() { g.work += initialBudget - budget }()
\tif budget < 8 {
\t\treturn nil, nil
\t}
\tprobes := 0
'''
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('''\t\tprobes++
\t\tif sig, ok := g.s.optModelSignature''','''\t\tprobes++
\t\tif pol.yield != nil { pol.yield() }
\t\tif sig, ok := g.s.optModelSignature''',1)
s=s.replace('''\t\tprobes++
\t\tsig, ok := g.s.optModelSignature''','''\t\tprobes++
\t\tif pol.yield != nil { pol.yield() }
\t\tsig, ok := g.s.optModelSignature''',1)
p=Path('/workspace/scratch/59970b1bf780/zs-2742-candidate.go');p.write_text(s)
subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True)
s=p.read_text()
Path('studies/2742/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
