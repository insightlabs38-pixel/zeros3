from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func gf2IndexSourceRange(')
b=s.index('func gf2MatchLength(',a)
c=s.index('func gf2PrepareNativePatch(')
d=s.index('func bitPatchApplyFrame(',c)
stock=s[c:d].replace('func gf2PrepareNativePatch','func ma1018StockPrepare')
(p/'source'/'ma1018_oracle_test.go').write_text('package main\nimport ("crypto/sha256";"encoding/binary";"slices")\n'+stock)
part=s[c:d]
assert part.count('index := gf2IndexSource(base, cfg)')==1
part=part.replace('index := gf2IndexSource(base, cfg)','index := gf2IndexForTarget(base,target,cfg)')
helper='''// gf2IndexForTarget gates the source index on all byte-aligned target
// seeds. Every planner query is one of those words; false positives
// can only retain additional exact source index rows.
func gf2IndexForTarget(base,target []byte,cfg gf2MatchConfig)gf2Index{
 if min(len(base),len(target))<128<<10||max(len(base),len(target))>bitPatchMaxObject{
  return gf2IndexSource(base,cfg)
 }
 size:=1<<bits.Len(uint(len(target)*8-1))
 words:=make([]uint64,size/64)
 mask:=uint64(size-1)
 for i:=0;i+8<=len(target);i++{
  h:=gf2GateMix(binary.LittleEndian.Uint64(target[i:]))
  a,b:=h&mask,(h>>32)&mask
  words[a/64]|=uint64(1)<<(a%64)
  words[b/64]|=uint64(1)<<(b%64)
 }
 index:=make(gf2Index,min(len(target)/8,64<<10))
 for i:=0;i+8<len(base);i+=cfg.stride{
  for shift:=0;shift<cfg.alignments;shift++{
   bit:=i*8+shift
   key:=gf2Word(base,bit)
   h:=gf2GateMix(key)
   a,b:=h&mask,(h>>32)&mask
   if words[a/64]&(uint64(1)<<(a%64))==0||words[b/64]&(uint64(1)<<(b%64))==0{continue}
   hit:=index[key]
   if hit[0]==0{hit[0]=uint32(bit)+1}
   hit[1]=uint32(bit)+1
   index[key]=hit
  }
 }
 return index
}
func gf2GateMix(x uint64)uint64{
 x^=x>>30
 x*=0xbf58476d1ce4e5b9
 x^=x>>27
 x*=0x94d049bb133111eb
 return x^(x>>31)
}

'''
(p/'source'/'zeros3.go').write_text(s[:b]+helper+s[b:c]+part+s[d:])
