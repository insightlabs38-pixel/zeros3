package estimator

import (
 "math"
 "testing"
 "time"
)

func TestMA1537IsolatedAgreement(t *testing.T){
 for _,rtt:=range []time.Duration{2*time.Millisecond,100*time.Millisecond}{
  for _,dur:=range []time.Duration{120*time.Millisecond,2*time.Second}{
   a,b:=remoteLink{},candidateLink{}
   now:=time.Unix(100000,0)
   for _,n:=range []int64{32768,65536,512<<10,64<<20}{
    a.begin(now);b.begin(now)
    a.sampleRTT(rtt);b.sampleRTT(rtt)
    now=now.Add(dur)
    a.end(n,now);b.end(n,now)
    if math.Float64bits(a.bw)!=math.Float64bits(b.bw){t.Fatal(a.bw,b.bw)}
   }
  }
 }
}

func TestMA1537SustainedOverlap(t *testing.T){
 const MiB=1<<20
 for _,spec:=range []struct{name string;rtt,step time.Duration; part int64; group int; initial bool}{
  {"smooth",40*time.Millisecond,20*time.Millisecond,2*MiB,1,false},
  {"expired-sample",40*time.Millisecond,25*time.Millisecond,3*MiB,1,true},
  {"bursty",80*time.Millisecond,200*time.Millisecond,1*MiB,8,false},
  {"tiny",15*time.Millisecond,500*time.Microsecond,16<<10,1,false},
 }{
  t.Run(spec.name,func(t *testing.T){
   a,b:=remoteLink{},candidateLink{}
   now:=time.Unix(100000,0)
   if spec.initial {a.bw,b.bw=20*MiB,20*MiB}
   a.sampleRTT(spec.rtt);b.sampleRTT(spec.rtt)
   for i:=0;i<9;i++{a.begin(now);b.begin(now)}
   fast:=float64(spec.part*int64(spec.group))/spec.step.Seconds()
   n:=int(4*time.Second/spec.step)
   for i:=0;i<2*n;i++{
    step:=spec.step
    if i>=n{step*=4}
    now=now.Add(step)
    for k:=0;k<spec.group;k++{a.end(spec.part,now);b.end(spec.part,now)}
    for k:=0;k<spec.group;k++{a.begin(now);b.begin(now)}
    if i==n-1 || i==2*n-1 {
     truth:=fast;if i>=n{truth/=4}
     if a.inflight!=9 || b.inflight!=9 || (!spec.initial && a.bw!=0) || (spec.initial && a.bw!=20*MiB){
      t.Fatal("isolated estimator unexpectedly sampled a continuous trace")
     }
     t.Logf("MA1537 overlap fixture=%s slow=%t true_Bps=%.0f stock_Bps=%.0f periodic_Bps=%.0f ratio=%.3f",spec.name,i>=n,truth,a.bw,b.bw,b.bw/truth)
    }
   }
   now=now.Add(spec.rtt)
   for i:=0;i<9;i++{a.end(0,now);b.end(0,now)}
   if a.inflight!=0||b.inflight!=0 {t.Fatal("unbalanced linked counters")}
   t.Logf("MA1537 drain fixture=%s stock_Bps=%.0f periodic_Bps=%.0f",spec.name,a.bw,b.bw)
  })
 }
}

func TestMA1537CompletionQuantization(t *testing.T) {
 // Completed-request accounting cannot see progress of the large
 // transfer. This is a negative control for the periodic estimator.
 const MiB=1<<20
 link:=candidateLink{}
 now:=time.Unix(100000,0)
 link.sampleRTT(40*time.Millisecond)
 link.begin(now) // long payload, modeled at another 64 MiB/s
 link.begin(now) // one flow completing an 8 MiB/s chain
 for i:=0;i<7;i++{
  now=now.Add(125*time.Millisecond)
  link.end(MiB,now)
  link.begin(now)
 }
 before:=link.bw/MiB
 if before<7 || before>11 {t.Fatal("control did not exhibit expected missing bytes",before)}
 now=now.Add(125*time.Millisecond)
 link.end(64*MiB,now);link.end(MiB,now)
 after:=link.bw/MiB
 t.Logf("MA1537 mixed-visibility before_long_completion_MiBs=%.3f at_drain_MiBs=%.3f modeled_total_MiBs=72",before,after)
}
