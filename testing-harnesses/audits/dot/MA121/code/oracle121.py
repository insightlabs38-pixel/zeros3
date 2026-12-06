#!/usr/bin/env python3
import pathlib,re,sys
s=pathlib.Path(sys.argv[1]).read_text()
def section(a,b):
    return s[s.index(a):s.index(b,s.index(a))]
code=section('type repCLsigp struct','// SniffKind picks')
code=code[:code.rfind('// Port source:')]
names=['repCLsigp','repCLParseSig','repCLCountSig','repCLparseSigMode','repCLparseSigInto']
for a,b in [('func repCLderiveMarksAt','// ValidateBodies marks'),('func repCLcompactBlobSlotsAt','// Port source: zeros3-z3/clrz3/helpers_at.go\n// Mechanically impossible')]:
    if a.startswith('func repCLcompactBlob'):
        code+=section(a,'func repCLbuildSecsAt')
    else:
        code+=section(a,b)
names+=['repCLderiveMarksAt','repCLcompactBlobSlotsAt','repCLcountCompactSlotsAt']
code = re.sub(r'\b(?:'+'|'.join(names)+r')\b',lambda m:m[0]+'Stock121',code)
pathlib.Path(sys.argv[2]).write_text('package main\n\n'+code)
