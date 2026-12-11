from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (r *rawSampler) saving(')
b=s.index('// benefit is',a)
s=s[a:b]
s=s.replace(') saving(',') ma1334RankSaving(',1)
a=s.index('\tends := make(')
b=s.index('\t\tf, ok := got[i]',a)
s=s[:a]+'''  var total int64
  for _,e:=range es {total+=int64(e.logical)}
  if total==0{return 0,nil}
  type draw struct{ at int64; order int}
  var draws [rawSampleStrata]draw
  rng := rand.New(rand.NewPCG(sealedPackKey(u.tier, u.ID), uint64(total)))
  for seq,k:=range rawSampleOrder {
    lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
    draws[seq]=draw{lo+rng.Int64N(max(1,hi-lo)),seq}
  }
  slices.SortFunc(draws[:],func(a,b draw)int{return cmp.Compare(a.at,b.at)})
  var idx [rawSampleStrata]int
  var end int64
  j:=0
  for i,e:=range es {
    end+=int64(e.logical)
    for j<len(draws)&&draws[j].at<end {idx[draws[j].order]=i;j++}
    if j==len(draws){break}
  }
  if j!=len(draws){return 0,errors.New("raw sample rank outside live record span")}
  got:=map[int]float64{}
  var sum float64
  var n int
  var read int64
  for _,i:=range idx {
'''+s[b:]
(p/'src/ma1334_trial_linux_test.go').write_text('package main\nimport("cmp";"slices";"errors";"math/rand/v2")\n'+s)
