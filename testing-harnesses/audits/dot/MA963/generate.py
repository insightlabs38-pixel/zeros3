from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type zipSeg struct');b=s.index('// zipAhead serves',a);r=s[a:b]
def replace(x,y):
 global r
 assert r.count(x)==1,x
 r=r.replace(x,y)
replace('units           [][]byte\n}', '''units [][]byte
 unitPayload []byte
 unitOffsets []uint32
}''')
replace('bad := func(what string) error','tableCap:=int64(cap(t))\n mode := ma963Mode.Load()\n bad := func(what string) error')
replace('var out, plain, cost int64','var out, plain, extra int64')
replace('for range nu {\n\t\t\t\tl, ok := uv()','''initial:=t
   if mode==1{ s.unitOffsets=make([]uint32,0,nu*2)}
   for range nu {
    l, ok := uv()''')
replace('s.units, t = append(s.units, t[:l]), t[l:]','''switch mode{
      case 0:s.units=append(s.units,t[:l])
      case 1:s.unitOffsets=append(s.unitOffsets,uint32(len(initial)-len(t)),uint32(l))
     }
     t=t[l:]''')
replace('''			}
		default:
			return nil, bad("segment type")''','''			}
   if mode!=0{s.unitPayload=initial[:len(initial)-len(t)] }
		default:
			return nil, bad("segment type")''')
replace('cost += int64(len(s.raw)+len(s.skel)) + 64','extra+=int64(cap(s.units))*24+int64(cap(s.unitOffsets))*4')
replace('c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)','c.env.Cache.putDerived(c.ID,segs,tableCap+int64(cap(segs))*int64(unsafe.Sizeof(zipSeg{}))+extra)')
replace('''	units := func(i int) ([]byte, error) {
		if i < 0 || i >= len(s.units) {
			return nil, repCorrupt("zip unit %d of %d", i, len(s.units))
		}
		return s.units[i], nil
	}''','''	remaining:=s.unitPayload
 next:=0
 units := func(i int) ([]byte,error) {
   if s.unitOffsets!=nil {
    if i<0 || i>=len(s.unitOffsets)/2 {return nil,repCorrupt("zip unit %d",i)}
    off,n:=s.unitOffsets[2*i],s.unitOffsets[2*i+1]
    return s.unitPayload[off:off+n],nil
   }
   if s.unitPayload!=nil {
    if i!=next {return nil,repCorrupt("zip sequential unit %d, expected %d",i,next)}
    u,k:=binary.Uvarint(remaining)
    if k<=0||u>uint64(len(remaining)-k){return nil,repCorrupt("zip sequential payload")}
    data:=remaining[k:k+int(u)];remaining=remaining[k+int(u):];next++
    return data,nil
   }
   if i<0||i>=len(s.units){return nil,repCorrupt("zip unit %d of %d",i,len(s.units))}
   return s.units[i],nil
 }''')
s=s[:a]+r+s[b:]
s=s.replace('\nimport (','\nimport (\n "unsafe"',1)
(p/'src/zeros3.go').write_text(s)
