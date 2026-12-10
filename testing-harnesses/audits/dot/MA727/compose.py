from pathlib import Path
p=Path("ma727/source/zeros3.go")
s=Path("df63/zeros3.go").read_text()
for number,start,stop in [(725,"func (s *Store) collectHistory(","// nsFailed"),(726,"func nsCmpBS(","\nfunc ")]:
 a=s.index(start);b=s.index(stop,a+len(start))
 src=Path(f"ma{number}/source/zeros3.go").read_text()
 c=src.index(start);d=src.index(stop,c+len(start))
 inc=Path("df62/zeros3.go").read_text()
 ia=inc.index(start);ib=inc.index(stop,ia+len(start))
 assert s[a:b]==inc[ia:ib], f"DF63 touched {start}"
 assert s[a:b]!=src[c:d]
 s=s[:a]+src[c:d]+s[b:]
p.write_text(s)
