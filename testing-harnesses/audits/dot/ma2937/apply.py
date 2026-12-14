from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p="func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {\n"
a=s.index(p)
b=s.index("\n\tif s.authMay() {",a)
old=s[a:b]
assert "files: map[[32]byte]bool{}, " in old
new=old.replace("newAuthReachCtx","newAuthReachScratch",1).replace("a := &authReachCtx","return &authReachCtx",1).replace("files: map[[32]byte]bool{}, ","",1)
new+="\n}\n\n"+p+"\ta := s.newAuthReachScratch(res)\n\ta.files = map[[32]byte]bool{}"
s=s[:a]+new+s[b:]
a,b=s.index("func (s *Store) authAvailable("),s.index("type authVLoc struct")
w=s[a:b]
old="\ta := s.newAuthReachCtx(&res)"
assert w.count(old)==1
new="""	var a *authReachCtx
	if ma2937Bare.Load() {
		a = s.newAuthReachScratch(&res)
	} else {
		a = s.newAuthReachCtx(&res)
	}"""
w=w.replace(old,new,1)
s=s[:a]+"var ma2937Bare atomic.Bool\n\n"+w+s[b:]
Path(sys.argv[2]).write_text(s)
