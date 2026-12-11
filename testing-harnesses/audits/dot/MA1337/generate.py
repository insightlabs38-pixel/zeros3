from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
f=(q/'ma1336/src/ma1336_trial_linux_test.go').read_text().replace('ma1336StreamSaving','ma1337StreamSaving')
(p/'src/ma1337_trial_linux_test.go').write_text(f)
t=(q/'ma1336/src/ma1336_rank_linux_test.go').read_text()
t=t.replace('MA1336StreamSampleRanks','MA1337ColdSampler').replace('MA1336 n=','MA1337 n=').replace('ma1336StreamSaving','ma1337StreamSaving')
t=t.replace('"runtime"','"runtime"\n"os"\n"syscall"')
t=t.replace('[]int64{0, 127 << 10, 128 << 10, rawPassSampleBytes}','[]int64{rawPassSampleBytes}')
t=t.replace('for range 3 {','for range 1 {')
a='runtime.GC()'
assert t.count(a)==1
t=t.replace(a,'''runtime.GC()
                    pf,e:=os.Open(p.path)
                    mustOK(t,e)
                    if _,_,e:=syscall.Syscall6(syscall.SYS_FADVISE64,pf.Fd(),0,0,4,0,0);e!=0{t.Fatal(e)}
                    mustOK(t,pf.Close())
                    before,_:=df72IO()''')
t=t.replace('elapsed := time.Since(start)','elapsed := time.Since(start)\n after,_:=df72IO()')
t=t.replace('ns=%d scans=%d','ns=%d scans=%d device_read=%d').replace('elapsed.Nanoseconds(), scanCount)','elapsed.Nanoseconds(), scanCount,after-before)')
assert 'device_read' in t
(p/'src/ma1337_rank_linux_test.go').write_text(t)
