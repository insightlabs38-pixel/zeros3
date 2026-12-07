from pathlib import Path
import re,sys
src,out=map(Path,sys.argv[1:])
s=src.read_text()
def take(a,b):
 i=s.index(a);j=s.index(b,i+len(a));return s[i:j]
tier=take("type tier uint8","\nconst (\n\ttierMarkerName")
tier_str=take("func (t tier) String()","\nfunc parseTier")
info=take("type packInfo struct {","\nfunc newPackInfo")
gone=take("func (st *packState) isGone(","\n// live reports")
p=s.index("type liveGraph struct {")
dtype=re.search(r"packs\s+(map\[\[2\]string\]\w+)",s[p:])[1]
defs=take("func graphPackSet(","\n// graphInstall")
out.write_text("package main\n"+tier+"\n"+tier_str+"\n"+info+"\ntype packState struct { packs []packInfo; gone []uint64 }\ntype liveGraph struct{ packs "+dtype+" }\n"+gone+"\n"+defs)
