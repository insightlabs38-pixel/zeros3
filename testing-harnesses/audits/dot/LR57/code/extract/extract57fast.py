"""Produce the validation-only helper from the pinned engine's ordinary parser."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text(); a=s.index('func repSNParse(');end=s.index('\n// Port source:',a)
f=s[a:end]
f=f.replace('func repSNParse(src []byte, lim repSNLimits) (decoded []byte, cmds []repSNCmd, err error)', 'func lr57CommandsOnly(src []byte, lim repSNLimits) (cmds []repSNCmd, err error)')
f=f.replace('out := make([]byte, 0, ulen)','out := 0')
f=f.replace('len(out)','out')
f=f.replace('out = append(out, src[s:s+int(ln)]...)','out += int(ln)')
f=f.replace('for i := uint32(0); i < c.Len; i++ { // byte by byte: copies may overlap\n\t\t\t\tout = append(out, out[out-int(c.Off)])\n\t\t\t}', 'out += int(c.Len)')
assert 'append(out,' not in f
f=f.replace('return nil, nil, ','return nil, ').replace('return out, cmds, nil','return cmds, nil')
Path(sys.argv[2]).write_text('package main\n\nimport ("encoding/binary";"fmt")\n\n'+f+'\n')
