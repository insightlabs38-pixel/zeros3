from pathlib import Path
import runpy,sys
base,dst,stock=map(Path,sys.argv[1:])
dst.write_bytes(base.read_bytes())
sys.argv=["ma2452/generate.py",str(dst),str(stock)]
runpy.run_path("ma2452/generate.py",run_name="__main__")
s=dst.read_text()
assert s.count("func (s *Store) verifyRepresentationsDeep(")==1
p=s.index("func (s *Store) verifyRepresentationsDeep(")
q=s.index("\n}\n",p)+3
body=s[p:q]
body=body.replace("The preview already treats", "The existing path already treats")

dst.write_text(s[:p]+body+s[q:])
s=base.read_text()
a,b=s.index("func (s *Store) Verify(deep bool)"),s.index("\ntype wholeProofInvalid")
old=s[a:b].replace("func (s *Store) Verify(","func (s *Store) ma2562OriginalVerify(",1).replace("s.verifyRepresentationsDeep(","s.ma2452StockDeepRepresentations(",1)
text=stock.read_text().replace('import ("errors";','import ("fmt";"errors";',1)
stock.write_text(text+"\n"+old)
