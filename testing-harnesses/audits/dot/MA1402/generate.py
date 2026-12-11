from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1396/src/zeros3.go').read_text()
a='type packCompressor struct {'
assert s.count(a)==1
s=s.replace(a,'''var ma1402Memo atomic.Bool
var ma1402Hits,ma1402Bytes,ma1402Batches atomic.Int64

'''+a+'\n ma1402Offline bool')
i=s.index('func (s *Store) carryLivePacksOnce(')
a='comp := newBlockCompressor(enc.Compress, enc.BlockLog)'
j=s.index(a,i)+len(a)
s=s[:j]+'''
 if comp!=nil{comp.ma1402Offline=enc.isolate&&!enc.verifiedRaw}
'''+s[j:]
a='preset = chooseSmallRecordContext(batch, read, comp)'
assert s.count(a)==1
s=s.replace(a,'''if ma1402Memo.Load()&&comp.ma1402Offline {
                // Retain at most 256 KiB of already verified training input
                // until this stage finishes. Only the training phase writes it.
                original:=read
                var memo map[[32]byte][]byte
                used:=0
                keep:=func(sum [32]byte)([]byte,error){
                   if p,ok:=memo[sum];ok{return p,nil}
                   p,e:=original(sum)
                   if e==nil&&len(p)>0&&cap(p)<=256<<10-used{
                      if memo==nil{memo=make(map[[32]byte][]byte)}
                      memo[sum]=p
                      used+=cap(p)
                   }
                   return p,e
                }
                preset=chooseSmallRecordContext(batch,keep,comp)
                if len(memo)>0{
                   ma1402Bytes.Add(int64(used));ma1402Batches.Add(1)
                   read=func(sum [32]byte)([]byte,error){
                      if p,ok:=memo[sum];ok{ma1402Hits.Add(1);return p,nil}
                      return original(sum)
                   }
                }
            }else{
              preset=chooseSmallRecordContext(batch,read,comp)
            }''')
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1398/src/ma1398_stage_fds_test.go').read_text().replace('MA1398','MA1402').replace('StageFDReuse','SampleMemo')
t=t.replace('defer ma1398Use.Store(false)','defer ma1402Memo.Store(false)').replace('defer ma1398Track.Store(false)','')
t=t.replace('ma1398Use.Store(mode == 1)','ma1402Memo.Store(mode == 1)')
t=t.replace('ma1398Opens.Store(0)\n\t\t\t\t\tma1398Track.Store(true)','ma1402Hits.Store(0);ma1402Bytes.Store(0);ma1402Batches.Store(0)')
t=t.replace('ma1398Track.Store(false)\n\t\t\t\t\topens := ma1398Opens.Load()','hits,held,batches:=ma1402Hits.Load(),ma1402Bytes.Load(),ma1402Batches.Load()')
t=t.replace('opens=%d ns=%d alloc=%d copied=%d","', 'hits=%d held=%d batches=%d ns=%d alloc=%d copied=%d","') if False else t
t=t.replace('opens=%d ns=%d alloc=%d copied=%d", many, mode, pair, opens,','hits=%d held=%d batches=%d ns=%d alloc=%d copied=%d", many, mode, pair, hits,held,batches,')
assert 'ma1398' not in t and 'opens' not in t
(p/'src/ma1402_sample_memo_test.go').write_text(t)
