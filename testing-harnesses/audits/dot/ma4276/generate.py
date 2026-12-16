#!/usr/bin/env python3
"""Switch only selection between validated MA4260 and stock in audit tests."""
from pathlib import Path
from sys import argv
p,o=map(Path,argv[1:])
s=p.read_text()
a=s.index('func (r *rawSampler) savingOf(')
z=s.index('func (r *rawSampler) savingOfPrefix',a)
piece=s[a:z]
assert piece.count('if u.Records >=')==1
piece=piece.replace('if u.Records >=','if ma4276Mask && u.Records >=')
piece=piece.replace('return r.savingOfMask','ma4276Calls++\n\t\treturn r.savingOfMask')
o.write_text(s[:a]+piece+s[z:])
