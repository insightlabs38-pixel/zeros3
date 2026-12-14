from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
decl="var ma2937Bare atomic.Bool\n\n"
assert s.count(decl)==1
s=s.replace(decl,"",1)
old="""	var a *authReachCtx
	if ma2937Bare.Load() {
		a = s.newAuthReachScratch(&res)
	} else {
		a = s.newAuthReachCtx(&res)
	}"""
assert s.count(old)==1
s=s.replace(old,"	a := s.newAuthReachScratch(&res)",1)
assert "ma2937Bare" not in s
Path(sys.argv[2]).write_text(s)
