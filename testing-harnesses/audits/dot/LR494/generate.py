from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr492/src/lr492_online_pacing_test.go').read_text().replace('lr492','lr494').replace('LR492','LR494')
def swap(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b,1)
swap('"slices"','"slices"\n "runtime"')
swap('latency time.Duration\n\tbegun   time.Duration\n\tburst   bool','latency,begun,tick,service time.Duration\n burst bool')
swap('duty    int\n\t\t\t}', 'duty int\n procs int\n background string\n}')
swap('arms := []arm{{"baseline", "2", -1}, {"unpaced", "2", 0}, {"duty50", "2", 50}, {"serial", "1", 0}}','''arms:=[]arm{
    {"baseline2","2",-1,2,""},{"unpaced2","2",0,2,""},{"serial2","1",0,2,""},
    {"adaptive2","2",0,2,"adaptive"},{"fixed2","2",0,2,"fixed"},
    {"baseline4","2",-1,4,""},{"unpaced4","2",0,4,""},{"serial4","1",0,4,""},
   }''')
# Four fixed rounds per arm; explicit full permutation in each round balances
# progress between CPU settings without turning two CPU settings into a new trace.
swap('idx := (slot + pair) % len(arms)','idx := (slot + 2*pair) % len(arms)\n if pair%2==1 { idx=(len(arms)-1-idx) }')
swap('t.Setenv("ZEROS3_MAINT_WORKERS", a.workers)','''t.Setenv("ZEROS3_MAINT_WORKERS", a.workers)
        oldProcs:=runtime.GOMAXPROCS(a.procs)
        defer runtime.GOMAXPROCS(oldProcs)''')
swap('samples[w] = append(samples[w], lr494Sample{time.Since(start.Add(tick)), began, burst})','''ended:=time.Since(start)
            samples[w] = append(samples[w],lr494Sample{ended-tick,began,tick,ended-began,burst})''')
swap('var bursts, quiet, firstBurst, overlap []time.Duration','var bursts,quiet,firstBurst,firstService,firstLag,allService,allLag,overlap []time.Duration')
swap('if x.burst && x.begun < burstWidth {\n\t\t\t\t\t\t\t\t\tfirstBurst = append(firstBurst, x.latency)\n\t\t\t\t\t\t\t\t}', '''allService=append(allService,x.service)
                                allLag=append(allLag,x.begun-x.tick)
                                if x.tick<burstWidth{
                                  firstBurst=append(firstBurst,x.latency)
                                  firstService=append(firstService,x.service)
                                  firstLag=append(firstLag,x.begun-x.tick)
                                }''')
swap('defer s.Close()','defer s.Close()\n s.backgroundYield=a.background')
swap('pace_us=%d packs_written=', 'pace_us=%d yield_us=%d packs_written=')
swap('rep.PaceMicros, rep.PacksWritten,','rep.PaceMicros,rep.YieldMicros,rep.PacksWritten,')
swap('workers=%s duty=%d burst_n=', 'workers=%s procs=%d duty=%d burst_n=')
swap('first_p99_us=%d overlap_n=', 'first_p99_us=%d first_service_p99_us=%d first_send_lag_p99_us=%d all_service_p99_us=%d all_send_lag_p99_us=%d overlap_n=')
swap('pair, a.workers, a.duty,','pair,a.workers,a.procs,a.duty,')
swap('q(firstBurst, 99).Microseconds(), len(overlap),','q(firstBurst,99).Microseconds(),q(firstService,99).Microseconds(),q(firstLag,99).Microseconds(),q(allService,99).Microseconds(),q(allLag,99).Microseconds(),len(overlap),')
(p/'src/lr494_online_pacing_test.go').write_text(s)
