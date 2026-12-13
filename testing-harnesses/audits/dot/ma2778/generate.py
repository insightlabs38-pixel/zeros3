from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func agReadSeal(")
b=s.index("\n}\n",a)+3
v=s[a:b]
sig,p=v.split("\n",1)
v=sig+"""
	return agReadSealCompare(f,seq,size,nil)
}

func agReadSealCompare(f *os.File, seq uint64, size int64, expected *[]agEnt) (ents []agEnt, end int64, ok bool) {
"""+p
x="""	p = p[k:]
	prev := int64(agHeaderLen)"""
assert v.count(x)==1
v=v.replace(x,"""	p = p[k:]
	if expected != nil && uint64(len(*expected)) != cnt {
		return nil,0,false
	}
	prev := int64(agHeaderLen)""")
x="""		ents = append(ents, e)"""
assert v.count(x)==1
v=v.replace(x,"""		if expected == nil {
			ents = append(ents, e)
		} else if (*expected)[i] != e {
			return nil,0,false
		}""")
s=s[:a]+v+s[b:]
a=s.index("func (s *Store) agVerify(")
b=s.index("\n}\n",a)+3
v=s[a:b]
old="""		if g.sealed {
			if se, _, ok := agReadSeal(g.f, q, g.size); !ok || !slices.Equal(se, ents) {
				res.addIssue("corrupt", fmt.Sprintf("authority group %016x", q), "seal index disagrees with the frames")
			}
		}"""
new="""		if g.sealed {
			var match bool
			if ma2766VerifyMode == "compare" || ma2766VerifyMode == "both" {
				_, _, match = agReadSealCompare(g.f, q, g.size, &ents)
			} else {
				se, _, ok := agReadSeal(g.f, q, g.size)
				match = ok && slices.Equal(se, ents)
			}
			if !match {
				res.addIssue("corrupt", fmt.Sprintf("authority group %016x", q), "seal index disagrees with the frames")
			}
		}"""
assert v.count(old)==1
v=v.replace(old,new)
cond='(ma2766VerifyMode == "direct" || ma2766VerifyMode == "reuse")'
assert v.count(cond)==1
v=v.replace(cond,'(ma2766VerifyMode == "direct" || ma2766VerifyMode == "reuse" || ma2766VerifyMode == "both")')
s=s[:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
