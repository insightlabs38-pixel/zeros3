from pathlib import Path
s=Path("ma736/source/zeros3.go").read_text().replace("ma736","ma737")
a=s.index("func (s *Store) ma737StreamHistory("); b=s.index("func (s *Store) ma737DirectHistory(",a)
s=s[:a]+s[b:]
a=s.index("\tif ma737Mode == 2 && obs == nil")
b=s.index("\t} else {\n\t\tvar histObjs",a)+len("\t} else {\n")
c=s.index("\n\tif ma737Meter",b)
part=s[b:c]
assert part.endswith("\n\t}")
stock="\n".join(l[1:] if l.startswith("\t") else l for l in part[:-3].splitlines())
old="\tfor _, o := range histObjs {"
assert stock.count(old)==1
stock=stock.replace(old,"\tif ma737Mode&2 != 0 { steps = slices.Grow(steps, len(histObjs)) }\n"+old)
s=s[:a]+stock+s[c:]
s=s.replace("if ma737Mode == 1", "if ma737Mode&1 != 0")
Path("ma737/source/zeros3.go").write_text(s)
s=Path("ma736/source/ma736_test.go").read_text().replace("MA736","MA737").replace("ma736","ma737")
s=s.replace("for mode := range 3", "for mode := range 4").replace("for round := range 7","for round := range 9").replace("for slot := range 3","for slot := range 4").replace("(slot + round) % 3","(slot + round) % 4")
a='rr, e := r.reachabilityScan(false, nil)\n\t\t\t\t\twall, cpu'
b='''var rr reachabilityResult
                    for range 4 {
                        rr,e=r.reachabilityScan(false,nil)
                        if e!=nil {t.Fatal(e)}
                    }
                    wall, cpu'''
assert s.count(a)==1
s=s.replace(a,b)
Path("ma737/source/ma737_test.go").write_text(s)
