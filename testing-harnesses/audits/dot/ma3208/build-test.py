from pathlib import Path
import sys,subprocess
a,b=map(Path,sys.argv[1:])
s=subprocess.check_output(['gofmt',str(a)],text=True).replace('TestMA3204PointCopyInventory','TestMA3208SignedPointCopy')
i=s.index('\t\t\tfor round := 0;')
j=s.index('\n\t\tt.Log("MA3204 exact signed copy bodies=24")',i)
s=s[:i]+'''            for round,ord:=range [][]int{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{1,0,2},{2,1,0}}{
                for _,arm:=range ord{
                    ma3204Point.Store(arm==1)
                    dest:=fmt.Sprintf("/b/copy-%d-%d-%d",count,round,arm)
                    hdr:=map[string]string{"X-Amz-Copy-Source":"/b/src"}
                    runtime.GC()
                    ma3204InventoryRows.Store(0)
                    var a,z runtime.MemStats
                    runtime.ReadMemStats(&a)
                    tick:=time.Now();cpu:=fb13CPU()
                    status,out,e:=cfg.signAndDo(context.Background(),http.MethodPut,dest,nil,hdr)
                    elapsed:=time.Since(tick);cp:=fb13CPU()-cpu
                    runtime.ReadMemStats(&z)
                    mustOK(t,e)
                    if status.StatusCode!=200||!bytes.Contains(out,[]byte("CopyObjectResult")){t.Fatal("bad signed copy",status.StatusCode)}
                    scanned:=ma3204InventoryRows.Load()
                    if (arm==1&&scanned!=0)||(arm!=1&&scanned<int64(count+1)){
                        t.Fatal("signed copy did not exercise inventory discrepancy",count,arm,scanned)
                    }
                    response,got,e:=cfg.signAndDo(context.Background(),http.MethodGet,dest,nil,nil)
                    mustOK(t,e)
                    if response.StatusCode!=200||!bytes.Equal(got,b){t.Fatal("signed exact content mismatch",count,round,arm,response.StatusCode)}
                    t.Logf("MA3208_RESULT corpus=%s-%d round=%d arm=%d alloc=%d cpu_ns=%d elapsed_ns=%d inventory_rows=%d exact=1 payload=%d",t.Name(),count,round,arm,z.TotalAlloc-a.TotalAlloc,cp.Nanoseconds(),elapsed.Nanoseconds(),scanned,len(got))
                }
            }
        }'''+s[j:]
s=s.replace('[]int{0, 64, 512}','[]int{0, 512}').replace('MA3204 exact signed copy bodies=24','MA3208 exact signed copy bodies=36')
k=s.index('\nfunc TestMA3204BrokenClosure')
s=s[:k].replace("var parts [8][]byte","if man.TotalLength!=int64(len(b)) || man.ObjectSHA256!=fmt.Sprintf(\"%x\",sha256.Sum256(b)){t.Fatal(\"source manifest did not match fixture\")}\n var parts [8][]byte")
b.write_text(s)
