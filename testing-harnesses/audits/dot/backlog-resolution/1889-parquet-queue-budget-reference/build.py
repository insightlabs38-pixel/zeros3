import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('func repPQdecodeRangeMemo(');z=s.index('// repPQreplayTokens bounds',a);v=s[a:z]
v=v.replace('func repPQdecodeRangeMemo(', 'func refPQQueue1889(').replace('memo *repPQpageMemo) (repPQRangeStats, error)', 'memo *repPQpageMemo, bounded bool, capBytes int64, gauge *pqGauge1889) (repPQRangeStats, error)')
v=v.replace('done chan struct{}','done chan struct{}\n        charge,cached int64')
v=v.replace('q = q[1:]','gauge.release(q[0].charge,q[0].cached)\n            q = q[1:]')
v=v.replace('if workers > 1 {\n\t\t\t\tp := &pending{a: a, z: z, b: b, done: make(chan struct{})}', '''if workers > 1 {
                if bounded {if err := drain(workers-1); err != nil {return d.stats,err}}
                p := &pending{a:a,z:z,b:b,done:make(chan struct{}),cached:int64(len(b))}
                gauge.acquire(0,p.cached,0)''')
v=v.replace('j.values, j.levels = bytes.Clone(j.values), bytes.Clone(j.levels)', '''charge:=int64(len(j.values))+int64(len(j.levels))+s.Total
            if !gauge.acquire(charge,0,capBytes) {
                if err:=drain(0);err!=nil{return d.stats,err}
                if !gauge.acquire(charge,0,capBytes){
                    gauge.serial()
                    repPQreplayTokens<-struct{}{}
                    b,e:=repPQpageFinish(repPQNewCompressor(repPQCodecNone,d.lim),j)
                    <-repPQreplayTokens
                    if e!=nil{return d.stats,e}
                    if int64(len(b))!=s.Total{return d.stats,repPQrecipeErr("segment rebuilt as %d bytes, expected %d",len(b),s.Total)}
                    if admit{memo.put(si,b)}
                    if _,e=w.Write(b[a:z]);e!=nil{return d.stats,e}
                    continue
                }
            }
            j.values, j.levels = bytes.Clone(j.values), bytes.Clone(j.levels)''')
v=v.replace('p := &pending{a: a, z: z, done: make(chan struct{})}','p := &pending{a:a,z:z,done:make(chan struct{}),charge:charge}')
assert v.count('gauge.acquire')==3 and v.count('gauge.release')==1
head='''package main
import("bytes";"io";"sync")
type pqGauge1889 struct{mu sync.Mutex; cur,peak,cacheCur,cachePeak,n,countPeak,fallback int64}
func(g *pqGauge1889)acquire(charge,cached,cap int64)bool{
 g.mu.Lock();defer g.mu.Unlock()
 if cap>0&&charge>cap-g.cur{return false}
 g.cur+=charge;g.cacheCur+=cached;g.n++
 g.peak=max(g.cur,g.peak);g.cachePeak=max(g.cacheCur,g.cachePeak);g.countPeak=max(g.countPeak,g.n);return true
}
func(g *pqGauge1889) release(charge,cached int64){g.mu.Lock();g.cur-=charge;g.cacheCur-=cached;g.n--;g.mu.Unlock()}
func(g *pqGauge1889)serial(){g.mu.Lock();g.fallback++;g.mu.Unlock()}
'''
(d/'stock_oracle_test.go').write_text(head+v)
