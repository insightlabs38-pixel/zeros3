"""Instrument a disposable native producer, not the preferred engine."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
pos=s.index('func (p *repIXPrefixIndex) Put(')
k=s.index('\n\treturn append(dst, p.ids[i][:n]...), nil',pos)
s=s[:k]+'''
	if lr68Observe != nil {
		lr68Observe(p, i)
	}'''+s[k:]
dst.write_text(s)
