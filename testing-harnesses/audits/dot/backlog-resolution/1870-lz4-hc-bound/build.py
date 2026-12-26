from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (h *hcLz4z3_hcState) wider(');b=s.index('\n// HCSeqs returns',a)
old=s[a:b]
needle='\tfor mi >= lowest && attempts > 0 {'
assert old.count(needle)==1
new=old.replace(needle,'''    // A match cannot extend beyond highLimit or back before lowLimit.
    // All state insertion has already happened; further chain walks cannot
    // replace the first maximum because every result update is strict.
    upper := highLimit-lowLimit
    for mi >= lowest && attempts > 0 && longest < upper {''')
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
a2=s.index('func hcLz4z3_hcRun(');b2=s.index('\nconst (\n\thcLz4z3_repUntested',a2)
a3=s.index('func hcLz4z3_hcOptSeqs(');b3=s.index('\n}',a3)+2
oracle=old.replace(') wider(',') stockWider1870(')+'\n'+s[a2:b2].replace('func hcLz4z3_hcRun(', 'func stockHCRun1870(').replace('hcLz4z3_hcOptSeqs(', 'stockHCOpt1870(').replace('.wider(','.stockWider1870(')+'\n'+s[a3:b3].replace('func hcLz4z3_hcOptSeqs(', 'func stockHCOpt1870(').replace('.wider(','.stockWider1870(')
Path(sys.argv[3]).write_text('package main\nimport "encoding/binary"\n'+oracle)
