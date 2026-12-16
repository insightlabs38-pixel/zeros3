from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (r *rawSampler) savingOf(')
j=s.index('// benefit is u\'s expected',i)
original=s[i:j]
alt=original.replace('func (r *rawSampler) savingOf(', 'func (r *rawSampler) ma4170SavingOf(',1)
start=alt.index('ends := make(')
end=alt.index('if !ok {',start)
alt=alt[:start]+'''var total int64
 for _,e:=range es{total+=int64(e.logical)}
 if total==0{return 0,nil}
 picks:=ma4170Picks(es,total,sealedPackKey(u.tier,u.ID))
 var seen [rawSampleStrata]int
 var savings [rawSampleStrata]float64
 var sum float64
 var n int
 var read int64
 for k,i:=range picks {
   var f float64
   ok:=false
   for prev:=0;prev<k;prev++ {
       if seen[prev]==i{f,ok=savings[prev],true;break}
   }
 '''+alt[end:]
alt=alt.replace('got[i] = f','').replace('sum += f','seen[k],savings[k]=i,f\n sum += f')
alt+='''
func ma4170Picks(es []packEntry,total int64,seed uint64) [rawSampleStrata]int {
 type probe struct{ at int64; index int }
 var points [rawSampleStrata]probe
 rng:=rand.New(rand.NewPCG(seed,uint64(total)))
 for i,k:=range rawSampleOrder {
  lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
  points[i]=probe{lo+rng.Int64N(max(1,hi-lo)),i}
 }
 slices.SortFunc(points[:],func(a,b probe)int{return cmp.Compare(a.at,b.at)})
 var out [rawSampleStrata]int
 next,pos:=0,int64(0)
 for i,e:=range es{
    pos+=int64(e.logical)
    for next<len(points)&&points[next].at<pos{
       out[points[next].index]=i
       next++
    }
    if next==len(points){break}
 }
 return out
}
'''
assert alt.count('got[')==0 and alt.count('ends')==0
s=s[:j]+alt+s[j:]
s=s[:i]+s[i:].replace('es = slices.DeleteFunc(es,','if ma4170Enabled.Load(){return r.ma4170SavingOf(u,es,limit)}\n es = slices.DeleteFunc(es,',1)
b.write_text(s)
