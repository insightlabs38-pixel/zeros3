from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go'
s=p.read_text()
a=s.index('type zsSeek struct'); b=s.index('// Mechanically extracted',a); z=s[a:b]
z='var ma801Mode int\n\n'+z.replace('first  []int // per frame: index of its first segment','first  []int // per frame: index of its first segment\n fallbackFree []bool')
needle='for fi := range s.Frames {\n\t\tif !s.Frames[fi].Skippable'
assert z.count(needle)==1
z=z.replace(needle,'''z.fallbackFree=make([]bool,len(s.Frames))
 for fi := range s.Frames {
  z.fallbackFree[fi]=!s.Frames[fi].Skippable
  for i:=range s.Frames[fi].Blocks {
   if s.Frames[fi].Blocks[i].Type==repZSBlockFallback { z.fallbackFree[fi]=false; break }
  }
  if !s.Frames[fi].Skippable''')
needle='for j := sg.block; j < len(f.Blocks); j++ {'
assert z.count(needle)==1
z=z.replace(needle,'''modelEnd:=len(f.Blocks)
 // With a verified reach table, no model in scope means the old windowStart
 // already asks for zero bytes. Retain the old full-window path otherwise.
 if ma801Mode&1!=0 && z.reach!=nil {
  modelEnd=min(modelEnd,sg.block+last-at)
 }
 for j := sg.block; j < modelEnd; j++ {''')
needle='for j := 0; j < sg.block; j++ {'
assert z.count(needle)==1
z=z.replace(needle,'''if ma801Mode&2!=0 && z.fallbackFree[sg.frame]{
  for j:=sg.block-1;j>=0;j--{
   k:=&f.Blocks[j]
   if k.Type!=repZSBlockCompressed{continue}
   if tree<0 && k.LitMode==repZSlitComp{tree=j}
   if k.NSeq>0{
    for x:=range def{if def[x]<0 && k.Modes>>uint(6-2*x)&3!=3{def[x]=j}}
   }
   if tree>=0 && def[0]>=0 && def[1]>=0 && def[2]>=0{break}
  }
  return st,apply()
 }
 for j := 0; j < sg.block; j++ {''')
p.unlink();p.write_text(s[:a]+z+s[b:])
