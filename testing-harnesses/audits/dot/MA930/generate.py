from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func (gitDecoder) Decode(')
b=s.index('// Expand: the streams',a)
r=s[a:b]
needle='fetched++\n\t\treturn c.getExact([32]byte(id), size[id])'
assert r.count(needle)==1
r=r.replace(needle,'''mode:=ma930Mode.Load()
  batch:=[4]int{0,24,24,96}[mode]
  if batch>0&&fetched%batch==0{
   var hints [96][32]byte
   ask:=hints[:0]
   for _,piece:=range pieces[fetched:min(fetched+batch,len(pieces))]{
    if piece.size>0&&piece.size<=repDirectMax{ask=append(ask,piece.sha)}
   }
   if mode==1{c.prefetch(ask)}else{c.prefetchSet(ask)}
  }
  fetched++
  return c.getExact([32]byte(id), size[id])''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
