from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1168/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('hits int\n cost,logical int64','hits,logical atomic.Int64\n cost int64')
one('c.ma1168Memo.hits++;c.ma1168Memo.logical+=int64(len(data))','c.ma1168Memo.hits.Add(1);c.ma1168Memo.logical.Add(int64(len(data)))')
one('int64(ma1168Memo.hits)','ma1168Memo.hits.Load()')
one('ma1168ReuseBytes.Store(ma1168Memo.logical)','ma1168ReuseBytes.Store(ma1168Memo.logical.Load())')
one('''func (s *Store) stageRecordsParallel(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error) error {''','''func (s *Store) stageRecordsParallel(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error) error {
 ma1170ParallelCalls.Add(1)
 var memo *ma1168Prepared
 if tmpl!=nil&&!tmpl.native&&!tmpl.preset&&tmpl.blockLog==0&&tmpl.blk==nil{
  memo=tmpl.ma1168Memo
 } else if tmpl!=nil&&tmpl.ma1168Memo!=nil {ma1170OtherContexts.Add(1)}
''')
one('''r.logical = len(r.data)
			payload, codec := comp.encode(r.data)''','''r.logical = len(r.data)
 if memo!=nil{
  if m,ok:=memo.items[batch[lo+k].sum];ok&&m.logical==r.logical{
   r.payload,r.codec=m.payload,m.codec
   if m.codec==packCodecRaw{r.payload=r.data}
   memo.hits.Add(1);memo.logical.Add(int64(r.logical));ma1170ParallelHits.Add(1)
   return
  }
 }
 payload, codec := comp.encode(r.data)''')
(p/'src/zeros3.go').write_text(s)
