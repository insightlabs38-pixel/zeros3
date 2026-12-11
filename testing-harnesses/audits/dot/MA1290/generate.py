from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1286/src/zeros3.go').read_text().replace('ma1286','ma1290')
a='ma1290HeapAfterPut()'
assert s.count(a)==1
s=s.replace(a,'')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1286/src/ma1286_test.go').read_text().replace('ma1286','ma1290').replace('MA1286','MA1290').replace('PostUploadSnapshotLifetime','CompareEarlyProofTiming')
t=t.replace('{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20},','{"single-small",1,950<<10},{"single-wide",1,15<<20},{"single-wide-delayed",1,15<<20},')
t=t.replace('pair := range 4','pair := range 6')
a='var ma1290PostHeap'
b='type ma1290Delay struct'
i=t.index(a);j=t.index(b,i)
t=t[:i]+t[j:]
t=t.replace(' heap_base=%d heap_post_put=%d heap_delta=%d','')
t=t.replace(', x.HeapAlloc, ma1290PostHeap, int64(ma1290PostHeap)-int64(x.HeapAlloc)','')
assert 'ma1290PostHeap' not in t and 'single-wide-delayed",1,15<<20' in t
(p/'src/ma1290_test.go').write_text(t)
