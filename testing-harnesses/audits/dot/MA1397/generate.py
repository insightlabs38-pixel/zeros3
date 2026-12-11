from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1396/src/zeros3.go').read_text()
i=s.index('func (s *Store) stageRecordsParallel(')
j=s.index('// publishPack verifies',i)
body=s[i:j]
a='''	prepare := func(lo, hi int) []stagedRecord {
		out := make([]stagedRecord, hi-lo)'''
b='''    budget:=0
    switch ma1397SlabMode.Load(){case 1:budget=64<<10;case 2:budget=256<<10}
    type window struct{lo int; recs []stagedRecord; slab []byte}
    var idle chan []byte
    if budget>0{idle=make(chan []byte,2)}
    recycle:=func(b []byte){if b!=nil{select{case idle<-b:default:}}}
    prepare:=func(lo,hi int)window{
        out:=make([]stagedRecord,hi-lo)
        var slab []byte
        var init sync.Once
        var pos atomic.Int64'''
assert body.count(a)==1
body=body.replace(a,b)
a='''if codec != packCodecRaw {
				payload = bytes.Clone(payload) // the encoder reuses its buffer
			}'''
b='''if codec != packCodecRaw {
                arenaCopy:=false
                n:=int64(len(payload))
                if n<=int64(budget)&&budget>0{
                  init.Do(func(){select{case slab=<-idle:default:slab=make([]byte,budget)}})
                  for{
                    old:=pos.Load()
                    next:=old+n
                    if next>int64(len(slab)){break}
                    if pos.CompareAndSwap(old,next){
                      dst:=slab[old:next:next]
                      copy(dst,payload)
                      payload=dst
                      arenaCopy=true
                      ma1397Hits.Add(1)
                      break
                    }
                  }
                }
                if !arenaCopy{
                  payload=bytes.Clone(payload)
                  ma1397Clones.Add(1)
                }
			}'''
assert body.count(a)==1
body=body.replace(a,b)
a='''		return out
	}
	type window struct {
		lo   int
		recs []stagedRecord
	}'''
assert body.count(a)==1
body=body.replace(a,'''        return window{lo,out,slab}
    }''')
a='go func() { ch <- window{lo, prepare(lo, hi)} }()'
assert body.count(a)==1
body=body.replace(a,'go func(){ch<-prepare(lo,hi)}()')
a='''defer func() {
		if pending != nil {
			<-pending
		}
	}'''
assert body.count(a)==1
body=body.replace(a,'''var current []byte
    defer func(){
      recycle(current)
      if pending!=nil{recycle((<-pending).slab)}
    }''')
a='''w := <-pending
		pending = nil'''
assert body.count(a)==1
body=body.replace(a,a+'\n current=w.slab')
a='''		}
	}
	return nil
}'''
assert body.endswith(a+'\n\n')
body=body[:-len(a+'\n\n')]+'''      }
      recycle(current)
      current=nil
   }
   return nil
}

'''
s=s[:i]+'''var ma1397SlabMode atomic.Int32
var ma1397Hits,ma1397Clones atomic.Int64
'''+body+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1395/src/ma1395_stage_retention_test.go').read_text().replace('MA1395','MA1397').replace('StageRetention','StageSlab')
t=t.replace('defer ma1395Drop.Store(false)','defer ma1397SlabMode.Store(0)')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('(pair + slot) % 2','(pair + slot) % 3').replace('ma1395Drop.Store(mode == 1)','ma1397SlabMode.Store(int32(mode))')
t=t.replace('ma1395ExtraHeld.Store(0)\n\t\t\t\t\tma1395Coded.Store(0)','ma1397Hits.Store(0)\n ma1397Clones.Store(0)')
a=t.index('held, coded := ma1395ExtraHeld.Load()')
b=t.index('\n\t\t\t\t}',a)
t=t[:a]+'''hits,clones:=ma1397Hits.Load(),ma1397Clones.Load()
      if mode==0&&hits!=0{t.Fatal("stock used a slab")}
      if shape=="compressible"&&(hits+clones==0||mode>0&&hits==0){t.Fatal("codec workload not exercised")}
      t.Logf("MA1397 shape=%s mode=%d pair=%d slab_payloads=%d clone_payloads=%d ns=%d alloc=%d",shape,mode,pair,hits,clones,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
'''+t[b:]
assert 'ma1395' not in t
(p/'src/ma1397_stage_slab_test.go').write_text(t)
