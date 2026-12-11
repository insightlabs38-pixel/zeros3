from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (r *rawSampler) saving(')
b=s.index('// benefit is',a)
old=s[a:b]
i=old.index('\tgot := map')
j=old.index('\tfor _, k := range rawSampleOrder',i)
k=old.index('\t\tf, ok := got[i]',j)
tail=old[i:j].split('\trng :=')[0]+'''
 for seq:=range samples{
     i,e:=samples[seq].i,samples[seq].e
'''+old[k:].replace('\t\t\te := es[i]\n','',1)
code='''package main
import("bufio";"cmp";"encoding/hex";"errors";"fmt";"math/rand/v2";"path/filepath";"slices")

func (r *rawSampler) ma1336StreamSaving(u packUsage,limit int64)(float64,int,error){
 if u.CompressedRecs>0||u.LiveLogicalBytes==0{return 0,0,nil}
 path:=r.st.packs[u.idx].path
 f,e:=openPackScan(path)
 if e!=nil{return 0,0,e}
 defer f.Close()
 st,e:=f.Stat()
 if e!=nil{return 0,0,e}
 type draw struct{ at int64; order int}
 type sample struct{i int;e packEntry}
 var draws [rawSampleStrata]draw
 var samples [rawSampleStrata]sample
 total:=u.LiveLogicalBytes
 rng:=rand.New(rand.NewPCG(sealedPackKey(u.tier,u.ID),uint64(total)))
 for seq,k:=range rawSampleOrder{
  lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
  draws[seq]=draw{lo+rng.Int64N(max(1,hi-lo)),seq}
 }
 slices.SortFunc(draws[:],func(a,b draw)int{return cmp.Compare(a.at,b.at)})
 var end int64
 next:=0
 var seen packDigestSet
 br:=bufio.NewReaderSize(nil,64<<10)
 base,e:=scanPackLayout(f,st.Size(),br,func(n uint64){seen.reset(n)},func(i uint64,row *packEntry)error{
  seen.add(&row.sha)
  if isPackDict(row.codec)||!r.live.has(row.sha){return nil}
  end+=int64(row.logical)
  for next<len(draws)&&draws[next].at<end {
   samples[draws[next].order]=sample{int(i),*row};next++
  }
  return nil
 })
 if e!=nil{return 0,1,e}
 passes:=1
 if seen.hits!=0 {
  dup:=make(map[[32]byte]struct{},2*seen.hits)
  proof,e:=scanPackLayout(f,st.Size(),br,nil,func(i uint64,row *packEntry)error{
   w,b:=seen.slot(&row.sha)
   if seen.again[w]&b==0{return nil}
   if _,ok:=dup[row.sha];ok{return fmt.Errorf("pack: index entry %d repeats chunk %x",i,row.sha)}
   dup[row.sha]=struct{}{}
   return nil
  })
  passes++
  if e!=nil{return 0,passes,e}
  if proof!=base{return 0,passes,errors.New("raw sample index changed during verification")}
 }
 id:=hex.EncodeToString(base[:])
 if filepath.Base(path)!=id+packFileSuffix{return 0,passes,fmt.Errorf("pack: file name does not match footer id %s",id)}
 if end!=total||next!=len(draws) {
  x,e:=r.saving(u,limit)
  return x,passes,e
 }
'''
tail=tail.replace('return 0, errRawSampleBudget','return 0, passes, errRawSampleBudget').replace('return 0, err','return 0, passes, err').replace('return sum / float64(n), nil','return sum / float64(n), passes, nil')
(p/'src/ma1336_trial_linux_test.go').write_text(code+tail)
t=(q/'ma1334/src/ma1334_rank_linux_test.go').read_text()
t=t.replace('MA1334','MA1336').replace('ExactSampleRanks','StreamSampleRanks').replace('var e error','var e error\n var scans int')
t=t.replace('for range 3 {','var scanCount int\n for range 3 {')
t=t.replace('f[mode], e = r.ma1334RankSaving(u, limit)','f[mode], scans, e = r.ma1336StreamSaving(u, limit)')
t=t.replace('errS[mode] = fmt.Sprint(e)','errS[mode] = fmt.Sprint(e)\n scanCount+=scans')
t=t.replace('read=%d alloc=%d ns=%d','read=%d alloc=%d ns=%d scans=%d')
t=t.replace('elapsed.Nanoseconds())','elapsed.Nanoseconds(),scanCount)')
(p/'src/ma1336_rank_linux_test.go').write_text(t)
