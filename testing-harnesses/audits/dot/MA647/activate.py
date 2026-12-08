from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''		opt.Apply, opt.ctx, opt.maxBytes, opt.online = true, ctx, maintOffloadBytes, true
		r, err := s.remoteOffload(opt)'''
b='''		opt.Apply, opt.ctx, opt.maxBytes, opt.online = true, ctx, maintOffloadBytes, true
		opt.reportOnce644 = true
		r, err := s.remoteOffload(opt)'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b).replace("audit-only trial, only ordinary online report timing", "sample final physical usage once for native maintenance"))
