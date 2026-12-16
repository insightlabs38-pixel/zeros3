from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text().replace('4068','4128')
s=s[:s.index('\nfunc TestMA4128FrameWire(')]
s=s.replace('\t"bytes"\n','')
s=s.replace('"runtime"','"runtime"\n "runtime/debug"')
s=s.replace('ma4128Mode = 0\n\t\t\tvar l','ma4128Mode = 0\n\t\t\tvar l')
a=s.index('\t\t\tvar stock proof')
b=s.index('\n\t\t\tt.Logf("MA4128 exact:',a)
s=s[:a]+'''            normal:=debug.SetMemoryLimit(-1)
            defer debug.SetMemoryLimit(normal)
            var stock proof
            for li,tx:=range []struct{name string;bytes int64}{{"native",normal},{"96MiB",96<<20},{"192MiB",192<<20}}{
                debug.SetMemoryLimit(tx.bytes)
                rounds:=4
                if testRace{rounds=1}
                for round:=range rounds{
                    for arm:=0;arm<2;arm++{
                        ma4128Mode=3*((round+arm+li)%2)
                        if round==0&&arm==0&&li==0{ma4128Mode=0}
                        l.close()
                        l.open()
                        before:=journalHash()
                        runtime.GC()
                        var a,b runtime.MemStats
                        runtime.ReadMemStats(&a)
                        now:=time.Now()
                        got,err:=l.s.AuthorityOptimize(context.Background(),p)
                        ns:=time.Since(now).Nanoseconds()
                        runtime.ReadMemStats(&b)
                        mustOK(t,err)
                        if got.Nodes<3||got.Applied!=0||got.Failed!=0||got.Written!=0||before!=journalHash(){
                            t.Fatal("not a stable dry run",got)
                        }
                        current:=exact(got)
                        if li==0&&round==0&&arm==0{
                            stock=current
                            if name=="tensor-history"&&stock.ZN7[0]==0{t.Fatal("no actual ZN7 option")}
                        }else if !reflect.DeepEqual(stock,current){
                            t.Fatal("plan changed",tx.name,ma4128Mode)
                        }
                        t.Logf("MA4128 planner shape=%s heap=%s round=%d arm=%d ns=%d alloc=%d gc=%d pause_ns=%d plan=%d",
                            name,tx.name,round,ma4128Mode,ns,b.TotalAlloc-a.TotalAlloc,b.NumGC-a.NumGC,b.PauseTotalNs-a.PauseTotalNs,got.Planned.Bytes)
                    }
                }
            }'''+s[b:]
Path(sys.argv[2]).write_text(s)
