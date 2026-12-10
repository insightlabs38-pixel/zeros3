from pathlib import Path
base=Path("df63/zeros3.go").read_text()
legacy=Path("df62/zeros3.go").read_text()
regions=[
 ("726","func nsCmpBS(b []byte, s string) int {","\nfunc "),
 ("733","func (s *Store) collectHistory(","// nsFailed records"),
 ("740","func (s *Store) reachabilityScanOpts(","\n\t// Stage 2:"),
 ("743","func (g *nsGen) decodeHistory(","// skipRef"),
]
s=base
def bounds(content,a,b):
 i=content.index(a)
 return i,content.index(b,i+len(a))
for n,a,b in regions:
 i,j=bounds(s,a,b)
 base_i,base_j=bounds(base,a,b)
 old=s[i:j]
 assert old==base[base_i:base_j],f"overlap: {a}"
 if n=="726":
  k,l=bounds(legacy,a,b)
  assert old==legacy[k:l]
 code=Path(f"ma{n}/source/zeros3.go").read_text()
 k,l=bounds(code,a,b)
 assert old!=code[k:l]
 s=s[:i]+code[k:l]+s[j:]
Path("ma745/source/zeros3.go").write_text(s)
