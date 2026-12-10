from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('type repZSmatchModel');b=s.index('func repZSlce',a);z=s[a:b]
z=z.replace('head   []uint32','smallHead []uint64\n head   []uint32',1)
old='return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}'
new='''m:=&repZSmatchModel{window:window,hbits:hb,prev:make([]uint32,size),mask:size-1,lo:math.MaxInt64}
 if ma807Mode!=0 && span>0 && span<=256<<10 {
  n:=uint32(1)<<bits.Len32(uint32(2*span-1))
  if int64(n)*8<=int64(1<<hb)*2 {m.smallHead=make([]uint64,n);return m}
 }
 m.head=make([]uint32,1<<hb)
 return m'''
assert z.count(old)==1;z=z.replace(old,new)
needle='func (m *repZSmatchModel) hash('
pos=z.index(needle)
z=z[:pos]+'''func (m *repZSmatchModel) smallSlot(h uint32) int {
  mask:=uint32(len(m.smallHead)-1)
  slot:=(h*2654435761)&mask
  for n:=0;n<len(m.smallHead);n++{
    entry:=m.smallHead[slot]
    if entry==0||uint32(entry>>32)==h+1{return int(slot)}
    slot=(slot+1)&mask
  }
  panic("bounded seek model span exceeded")
}
'''+z[pos:]
needle='for ; m.ins < limit; m.ins++ {'
assert z.count(needle)==1
z=z.replace(needle,'''if m.smallHead!=nil{
  for ;m.ins<limit;m.ins++{
    i:=m.ins-v.base
    h:=m.hash(v.buf[i:])
    slot:=m.smallSlot(h)
    m.prev[uint32(m.ins)&m.mask]=uint32(m.smallHead[slot])
    m.smallHead[slot]=uint64(h+1)<<32|uint64(uint32(m.ins)+1)
  }
  return
 }
 for ; m.ins < limit; m.ins++ {''')
needle='p := m.head[m.hash(cur)]'
assert z.count(needle)==1
z=z.replace(needle,'''var p uint32
 h:=m.hash(cur)
 if m.smallHead!=nil{p=uint32(m.smallHead[m.smallSlot(h)])}else{p=m.head[h]}''')
p.unlink();p.write_text(s[:a]+'var ma807Mode int\n\n'+z+s[b:])
