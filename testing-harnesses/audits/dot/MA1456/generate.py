from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert t.count(a)==1
t=t.replace(a,a+'\n\tif ma1456CaptureContext != nil { ma1456CaptureContext(data) }')
t=t.replace('func chooseSmallRecordContext(', 'var ma1456CaptureContext func([]byte)\n\nfunc chooseSmallRecordContext(',1)
(p/'src/zeros3.go').write_text(t)
s=(p.parent/'ma1452/src/ma1452_test.go').read_text()
s=s.replace('1452','1456').replace('SuffixWholePacks','ExactRescueWholePacks')
s=s.replace('defer func() { ma1456Suffix = false }()','defer func() { ma1456CaptureContext = nil }()').replace('\n\t\t\t\t\t\tma1456Suffix = arm == 1','')
a='path, es, e := s.stagePack(tierHot, picked, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))'
assert s.count(a)==1
s=s.replace(a,'''var path string
  var es []packEntry
  var e error
  exact,price,hold:=int64(0),int64(0),0
  if arm==0 {
  path,es,e=s.stagePack(tierHot,picked,read,func(_ compactCandidate,e error)error{return e},newBlockCompressor(true,0))
  }else{
  path,es,exact,price,hold,e=ma1456ExactFallback(s,picked,read)
  }''')
s=s.replace('ns=%d id=%x','ns=%d exact_size=%d direct_net=%d held_payload=%d id=%x').replace('post.TotalAlloc-pre.TotalAlloc, ns, id[:8]', 'post.TotalAlloc-pre.TotalAlloc,ns,exact,price,hold,id[:8]')
s=s.replace('id := sha256.Sum256(b)','if exact>0&&exact!=int64(len(b)){t.Fatal("exact byte accounting mismatch",exact,len(b))}\n id := sha256.Sum256(b)')
s=s.replace('p < 5','p < 4')
s=s.replace('id := sha256.Sum256(b)', 'id := sha256.Sum256(b)\n if arm==1&&exact==0&&stable[0]!=id{t.Fatal("unchanged-stock route diverged")}')
(p/'src/ma1456_test.go').write_text(s)
