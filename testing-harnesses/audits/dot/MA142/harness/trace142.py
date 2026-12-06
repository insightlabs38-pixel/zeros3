#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old="func openPackMode(path string, cached bool) (*packFile, error) {"
assert s.count(old)==1
s=s.replace(old,'''var tier142Opens atomic.Int64
var tier142Tracing atomic.Bool

'''+old+'''
	if tier142Tracing.Load() { tier142Opens.Add(1) }
''')
Path(sys.argv[2]).write_text(s)
