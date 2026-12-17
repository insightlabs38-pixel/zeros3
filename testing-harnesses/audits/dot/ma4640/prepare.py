from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace("TestMA4606SignedParityCoalescing","TestMA4640PacedParity")
s=s.replace(' "testing"', ' "testing"\n "sync"\n "time"')
assert ' "sync"' in s
a='\ths:=httptest.NewServer(NewServer(backend,creds,"us-east-1"));defer hs.Close()'
assert s.count(a)==1
s=s.replace(a,'''
 native:=NewServer(backend,creds,"us-east-1")
 shaper:=&pacer4640{}
 hs:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var lo,hi int64
  if r.Method==http.MethodGet {
   if n,_:=fmt.Sscanf(r.Header.Get("Range"),"bytes=%d-%d",&lo,&hi);n==2&&hi>=lo{shaper.wait(hi-lo+1)}
  }
  native.ServeHTTP(w,r)
 }))
 defer hs.Close()
''')
i=s.index('\t\tfor _,gap:=')
j=s.index('\ntype peer4582 ',i)
s=s[:i]+'''
  for _,dat:=range []struct{label string;delay time.Duration;bps int64}{
    {"near-fast",time.Millisecond,128<<20},{"near-bound",time.Millisecond,8<<20},
    {"far-fast",12*time.Millisecond,128<<20},{"far-bound",12*time.Millisecond,8<<20},
  }{
   for round:=0;round<3;round++{
    arms:=[]int64{-1,0,packParityBlock}
    for p:=range arms{
     gap:=arms[(p+round)%len(arms)]
     var windows [][2]int64
     for _,q:=range selected{
      if len(windows)>0&&gap>=0&&q.lo<=windows[len(windows)-1][1]+gap{
       windows[len(windows)-1][1]=max(windows[len(windows)-1][1],q.hi)
      }else{windows=append(windows,[2]int64{q.lo,q.hi})}
     }
     shaper.reset(dat.delay,dat.bps)
     before:=client.snapshot()
     start:=time.Now()
     blocks:=make([][][]byte,len(windows))
     errs:=make([][]error,len(windows))
     jobs:=make(chan [2]int,len(windows)*packParityMembers)
     var helperBytes int64
     for w,span:=range windows{
      blocks[w]=make([][]byte,packParityMembers)
      errs[w]=make([]error,packParityMembers)
      helperBytes+=(span[1]-span[0])*packParityMembers
      for h:=0;h<packParityMembers;h++{jobs<-[2]int{w,h}}
     }
     close(jobs)
     var group sync.WaitGroup
     for range 8{
      group.Add(1)
      go func(){
       defer group.Done()
       for pair:=range jobs{
        w,h:=pair[0],pair[1]
        span:=windows[w]
        body:=make([]byte,span[1]-span[0])
        var e error
        if h==0{
         _,e=paritySource.ReadAt(body,int64(lenPackParityHeader+packParityMembers*sha256.Size)+span[0])
        }else{
         _,e=dataSource.ReadAt(body,int64(h)*packParityBlock+span[0])
        }
        blocks[w][h],errs[w][h]=body,e
       }
      }()
     }
     group.Wait()
     exact:=0
     for w,span:=range windows{
      for _,e:=range errs[w]{must(e)}
      block:=blocks[w][0]
      for h:=1;h<packParityMembers;h++{subtle.XORBytes(block,block,blocks[w][h])}
      for _,q:=range selected{
       if q.lo<span[0]||q.hi>span[1]{continue}
       got:=block[q.lo-span[0]:q.hi-span[0]]
       if sha256.Sum256(got)!=q.sum||!bytes.Equal(got,data[q.lo:q.hi]){t.Fatal("invalid exact output",shape,dat.label,gap)}
       exact++
      }
     }
     elapsed:=time.Since(start)
     after:=client.snapshot()
     gets:=int64(len(windows)*packParityMembers)
     paced,shapedBytes:=shaper.receipt()
     if exact!=len(selected)||after.Gets-before.Gets!=gets||after.GetBytes-before.GetBytes!=helperBytes||paced!=gets||shapedBytes!=helperBytes{
      t.Fatal("signed/paced proof counters",shape,dat.label,gap,exact,gets,helperBytes,paced,shapedBytes,before,after)
     }
     t.Logf("MA4640 shape=%s profile=%s round=%d gap=%d gets=%d bytes=%d proofs=%d wall_us=%d",
       shape,dat.label,round,gap,gets,helperBytes,exact,elapsed.Microseconds())
    }
   }
  }
 }
}

type pacer4640 struct{
 mu sync.Mutex
 delay time.Duration
 bps,gets,bytes int64
 finish time.Time
}
func(p *pacer4640)reset(delay time.Duration,bps int64){
 p.mu.Lock();defer p.mu.Unlock()
 p.delay,p.bps,p.gets,p.bytes,p.finish=delay,bps,0,0,time.Time{}
}
func(p *pacer4640)wait(n int64){
 p.mu.Lock()
 delay,bps:=p.delay,p.bps
 p.mu.Unlock()
 if bps<=0{return}
 time.Sleep(delay)
 p.mu.Lock()
 now:=time.Now()
 if p.finish.Before(now){p.finish=now}
 p.finish=p.finish.Add(time.Duration(n*int64(time.Second)/bps))
 due:=p.finish
 p.gets++
 p.bytes+=n
 p.mu.Unlock()
 time.Sleep(time.Until(due))
}
func(p *pacer4640)receipt()(int64,int64){
 p.mu.Lock();defer p.mu.Unlock()
 return p.gets,p.bytes
}
'''+s[j:]
dst.write_text(s)
