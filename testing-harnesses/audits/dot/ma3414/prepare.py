from pathlib import Path
import sys
r=Path(__file__).resolve().parents[1]
s=(r/'ma3410'/'ma3410_test.go').read_text().replace('MA3410','MA3414')
s=s.replace('MixedSignedFollower','OfferedLoadSignedFollower')
old=''' n,rounds:=96,4
 if os.Getenv("MA3414_RACE")=="1"{n,rounds=24,1}
 for _,delay:=range []time.Duration{0,2*time.Millisecond}{'''
assert s.count(old)==1
s=s.replace(old,''' n,rounds:=288,3
 if os.Getenv("MA3414_RACE")=="1"{n,rounds=24,1}
 for _,shape:=range []struct{rate int; delay time.Duration}{{250,2*time.Millisecond},{700,2*time.Millisecond},{1400,2*time.Millisecond},{1400,0}}{
  delay:=shape.delay''')
s=s.replace('fmt.Sprintf("delay=%s/round=%d/early=%t",delay,i,early)','fmt.Sprintf("rate=%d/delay=%s/round=%d/early=%t",shape.rate,delay,i,early)')
p='''      barrier:=make(chan struct{})
      latency:=make([]int64,n)'''
assert s.count(p)==1
s=s.replace(p,'''      barrier:=make(chan struct{})
      planStart:=time.Now().Add(35*time.Millisecond)
      latency:=make([]int64,n)
      dispatchDelay:=make([]int64,n)''')
p='''         <-barrier
         t0:=time.Now()'''
assert s.count(p)==1
s=s.replace(p,'''         <-barrier
         t0:=planStart.Add(time.Duration(j)*time.Second/time.Duration(shape.rate))
         if dt:=time.Until(t0);dt>0{time.Sleep(dt)}
         dispatchDelay[j]=max(0,time.Since(t0).Nanoseconds())''')
s=s.replace('began:=time.Now();close(barrier);wg.Wait();elapsed:=time.Since(began)','close(barrier);wg.Wait();elapsed:=time.Since(planStart)\n      slices.Sort(dispatchDelay)')
p='''t.Logf("MA3414 delay=%d early=%t lane=%d count=%d units=%d elapsed_ns=%d p50_ns=%d p95_ns=%d",delay.Nanoseconds(),early,j,len(arr),units,elapsed.Nanoseconds(),arr[len(arr)/2],arr[(95*len(arr)-1)/100])'''
assert s.count(p)==1
s=s.replace(p,'''t.Logf("MA3414 rate=%d delay=%d early=%t lane=%d count=%d units=%d elapsed_ns=%d p50_ns=%d p95_ns=%d dispatch_p95_ns=%d",shape.rate,delay.Nanoseconds(),early,j,len(arr),units,elapsed.Nanoseconds(),arr[len(arr)/2],arr[(95*len(arr)-1)/100],dispatchDelay[(95*len(dispatchDelay)-1)/100])''')
Path(sys.argv[1]).write_text(s)
