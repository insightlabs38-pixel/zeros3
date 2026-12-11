from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1234/src/ma1234_test.go').read_text().replace('MA1234','MA1237').replace('ma1234','ma1237')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
repl('parts, payload, live, peak atomic.Int64', 'parts, payload, live, peak, first atomic.Int64\n started time.Time')
repl('t.parts.Add(1)', 't.first.CompareAndSwap(0,time.Since(t.started).Nanoseconds())\n  t.parts.Add(1)')
repl('v *ma1232View, parts []ma1237Part) error {','v *ma1232View, nparts int, part func(int)(ma1237Part,error)) error {')
s=s.replace('len(parts)', 'nparts',2)
repl('''for i, p := range parts {
		slots <- struct{}{}
		wg.Go''','''for i:=range nparts {
  p,e:=part(i)
  if e!=nil{errs[i]=e;break}
  slots <- struct{}{}
  wg.Go''')
repl('for pair := range 3', 'for pair := range 4')
a=s.index('				var parts []ma1237Part')
b=s.index('				wall := time.Since(start)',a)
s=s[:a]+'''    tracker.started=start
    scratch:=make([]byte,64<<10)
    q:=sha256.New()
    nparts:=int((payload.size+remotePartBytes-1)/remotePartBytes)
    var hashesDone time.Duration
    prepare:=func(i int)(ma1237Part,error){
     off:=int64(i)*remotePartBytes
     n:=min(remotePartBytes,payload.size-off)
     q.Reset()
     nn,e:=io.CopyBuffer(io.MultiWriter(h,q),io.NewSectionReader(&payload,off,n),scratch)
     if e!=nil{return ma1237Part{},e}
     if nn!=n{return ma1237Part{},io.ErrUnexpectedEOF}
     if i==nparts-1{hashesDone=time.Since(start)}
     return ma1237Part{i+1,off,n,hex.EncodeToString(q.Sum(nil))},nil
    }
    if mode==0 {
     parts:=make([]ma1237Part,nparts)
     for i:=range parts{p,e:=prepare(i);mustOK(t,e);parts[i]=p}
     mustOK(t,ma1237Parallel(ctx,rs,"replay",&payload,nparts,func(i int)(ma1237Part,error){return parts[i],nil}))
    }else{
     mustOK(t,ma1237Parallel(ctx,rs,"replay",&payload,nparts,prepare))
    }
    first:=time.Duration(tracker.first.Load())
    if first==0 || hashesDone==0 || mode==0&&first<hashesDone || mode!=0&&first>=hashesDone {
      t.Fatal("did not exercise intended request scheduling",mode,first,hashesDone)
    }
'''+s[b:]
repl('prehash_ns=%d through_complete_ns=%d','hashes_done_ns=%d first_part_ns=%d through_complete_ns=%d')
repl('prehash.Nanoseconds(), wall.Nanoseconds()', 'hashesDone.Nanoseconds(), first.Nanoseconds(), wall.Nanoseconds()')
(p/'src/ma1237_test.go').write_text(s)
