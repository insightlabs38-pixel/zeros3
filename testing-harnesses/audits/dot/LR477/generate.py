from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr473/src/zeros3.go').read_text()
a='var lr473ClusterMetadata atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'''
var lr477Projected atomic.Bool
var lr477Slots atomic.Int64

func(s *Store)lr477ReadRanks(ranks map[[32]byte]uint32)error{
  s.mu.Lock()
  g:=s.ns.gen
  v,release,e:=s.nsObjectView("")
  s.mu.Unlock()
  if e!=nil{return e}
  defer release()
  var scratch [96]byte
  var i uint32
  for v.next(){
    if i==^uint32(0){return fmt.Errorf("LR477 fixture rank exceeds uint32")}
    i++
    var sum [32]byte
    if v.from<0&&g!=nil{
      _,sum,e=objectRoot(v.payload,scratch[:0],g.strs)
    }else{
      var value *objectEntry
      value,e=v.value()
      if e==nil{sum=value.manifestSHA256}
    }
    if e!=nil{return e}
    if old,ok:=ranks[sum];ok&&old==0{ranks[sum]=i}
  }
  return v.err
}
''')
a='ranks,err:=s.lr473CurrentRanks()'
assert s.count(a)==1
s=s.replace(a,'''var ranks map[[32]byte]uint32
     var err error
     if lr477Projected.Load() {
       ranks=make(map[[32]byte]uint32)
       for _,pl:=range plans{
          if pl.t!=tierHot{continue}
          for _,batch:=range pl.batches{for _,r:=range batch{
             if live.hasManifest(r.sum){ranks[r.sum]=0}
          }}
       }
       err=s.lr477ReadRanks(ranks)
     }else{
       ranks,err=s.lr473CurrentRanks()
     }
     lr477Slots.Add(int64(len(ranks)))''')
(p/'src/zeros3.go').write_text(s)
