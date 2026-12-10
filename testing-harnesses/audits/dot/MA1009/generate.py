from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func gf2PrepareNativePatch(')
b=s.index('func bitPatchApplyFrame(',a)
r=s[a:b]
o='index := gf2IndexSource(base, cfg)'
assert r.count(o)==1
r=r.replace(o,'index := ma1009Index(base,target,cfg,ma1009Mode.Load())')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
t=(p.parent/'ma1008/src/ma1008_test.go').read_text().replace('MA1008','MA1009').replace('ma1008','ma1009').replace('"crypto/sha256"','"crypto/sha256"\n "encoding/binary"\n "math/bits"')
t=t.replace('[]int64{0, 1, 2, 4, 8, 15, 16}','[]int64{0, 1, 2, 3, 4, 16}').replace('[]int64{0,1,2,4,8,15,16}','[]int64{0,1,2,3,4,16}')
assert '15,16' not in t and '15, 16' not in t
t=t.replace('cpu=%d wall=%d B=%d N=%d copied=%d','cpu=%d wall=%d B=%d N=%d index=%d copied=%d')
t=t.replace('b.Mallocs-a.Mallocs, copied','b.Mallocs-a.Mallocs,ma1009Keys.Load(),copied').replace('b.Mallocs-a.Mallocs,copied','b.Mallocs-a.Mallocs,ma1009Keys.Load(),copied')
t+='''
var ma1009Keys atomic.Int64
func ma1009Mix(x uint64)uint64{
 x^=x>>30;x*=0xbf58476d1ce4e5b9;x^=x>>27;x*=0x94d049bb133111eb;return x^(x>>31)
}
func ma1009Index(base,target []byte,cfg gf2MatchConfig,mode int64)gf2Index{
 if mode==0||mode==16{
  idx:=gf2IndexSource(base,cfg);ma1009Keys.Store(int64(len(idx)));return idx
 }
 var exact map[uint64]struct{}
 var bitmap []uint64
 var bitsMask uint64
 if mode==3{
  exact=make(map[uint64]struct{},len(target))
 }else{
  nr:=1<<bits.Len(uint(max(64<<10,len(target)*8)-1))
  bitmap=make([]uint64,nr/64)
  bitsMask=uint64(nr-1)
 }
 set:=func(key uint64){
  if exact!=nil{exact[key]=struct{}{};return}
  h:=ma1009Mix(key)
  i,j:=h&bitsMask,(h>>32)&bitsMask
  bitmap[i/64]|=1<<(i%64)
  if mode!=1{bitmap[j/64]|=1<<(j%64)}
 }
 has:=func(key uint64)bool{
  if exact!=nil{_,ok:=exact[key];return ok}
  h:=ma1009Mix(key)
  i,j:=h&bitsMask,(h>>32)&bitsMask
  return bitmap[i/64]&(1<<(i%64))!=0&&(mode==1||bitmap[j/64]&(1<<(j%64))!=0)
 }
 for i:=0;i+8<=len(target);i++{set(binary.LittleEndian.Uint64(target[i:]))}
 capacity:=min(len(target)/8,64<<10)
 if mode==4{
  step:=cfg.stride*max(1,len(base)/cfg.stride/1024)
  yes,all:=0,0
  for i:=0;i+8<len(base);i+=step{
   for align:=range cfg.alignments{
    all++
    if has(gf2Word(base,i*8+align)){yes++}
   }
  }
  slots:=len(base)*cfg.alignments/cfg.stride
  capacity=min(slots,max(capacity, int(int64(slots)*int64(yes)*5/int64(max(1,all)*4))))
 }
 out:=make(gf2Index,capacity)
 for i:=0;i+8<len(base);i+=cfg.stride{
  for align:=range cfg.alignments{
   bit:=i*8+align
   h:=gf2Word(base,bit)
   if !has(h){continue}
   hit:=out[h]
   if hit[0]==0{hit[0]=uint32(bit)+1}
   hit[1]=uint32(bit)+1
   out[h]=hit
  }
 }
 ma1009Keys.Store(int64(len(out)))
 return out
}
func TestMA1009IndexRetention(t *testing.T){
 for _,x:=range []struct{name,src,target string}{
  {"released","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"shifted","jq-1.7.tar.gz",""},
 }{
  dir:="../../ma849/archives/"
  base,e:=os.ReadFile(dir+x.src);mustOK(t,e)
  var target []byte
  if x.target!=""{target,e=os.ReadFile(dir+x.target);mustOK(t,e)}else{
   base=base[:min(len(base),700<<10)]
   target=make([]byte,len(base)-1)
   for i:=range target{target[i]=base[i]>>5|base[i+1]<<3}
   for i:=32000;i<len(target);i+=16000{copy(target[i:],[]byte("intentional metadata edit"))}
  }
  cfg:=gf2MatchConfig{alignments:8,stride:4,minimum:8,extendBack:true,relative:true}
  for r:=range 3{
   arms:=[]int64{0,1,2,3,4,16}
   for j:=range arms{
    arm:=arms[(j+r)%len(arms)]
    runtime.GC()
    var a,z runtime.MemStats
    runtime.ReadMemStats(&a)
    ix:=ma1009Index(base,target,cfg,arm)
    runtime.GC();runtime.ReadMemStats(&z)
    t.Logf("MA1009 retained=%s round=%d arm=%d entries=%d heap=%d",x.name,r,arm,len(ix),int64(z.HeapAlloc)-int64(a.HeapAlloc))
    runtime.KeepAlive(ix)
   }
  }
 }
}

'''
(p/'src'/'ma1009_test.go').write_text(t)
