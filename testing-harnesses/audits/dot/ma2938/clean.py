from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("var ma2935Roster atomic.Uint32"),s.index("// verifyBodiesDeep")
w=s[a:b]
def swap(old,new):
    global w
    assert w.count(old)==1,old
    w=w.replace(old,new,1)
swap("var ma2935Roster atomic.Uint32\n\n","")
swap("\tmode    uint32\n","") if "\tmode    uint32\n" in w else None
# Field columns are set by gofmt; remove only the exact qualifying field.
import re
w,n=re.subn(r"(?m)^\tmode\s+uint32\n","",w)
assert n <= 1 and "\tmode " not in w
start=w.index("\ta.mode = ma2935Roster.Load()")
end=w.index("\n\tif s.authMay()",start)
w=w[:start]+w[end:]
a1=w.index("\t\tif a.mode == 0")
b1=w.index("\n\t\t// A damaged region",a1)
w=w[:a1]+"""		if len(list) < 4096 {
			a.files = map[[32]byte]bool{}
			for _, f := range list { a.files[f] = true }
		} else {
			a.ordered = list
			a.fence = make([]int, 257)
			cursor := 0
			for hi := range 256 {
				a.fence[hi] = cursor
				for cursor < len(list) && int(list[cursor][0]) == hi { cursor++ }
			}
			a.fence[256] = len(list)
		}
"""+w[b1:]
swap("if a.mode == 0 {\n\t\treturn a.files[sha]","if a.fence == nil {\n\t\treturn a.files[sha]")
swap("if a.mode == 0 {\n\t\tfiles =","if a.fence == nil {\n\t\tfiles =")
# Only the selected large path reaches the search.
a1=w.index("\tv := a.ordered\n")
b1=w.index("\tlo, hi := 0, len(v)",a1)
w=w[:a1]+"\ti := int(sha[0])\n\tv := a.ordered[a.fence[i]:a.fence[i+1]]\n"+w[b1:]
assert "ma2935" not in w and "a.mode" not in w
s=Path(sys.argv[1]).read_text()
a,b=s.index("var ma2935Roster atomic.Uint32"),s.index("// verifyBodiesDeep")
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
