from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace("MA662","LR333").replace("TestLR333HeadroomSigned","TestLR333GroupSigned")
s=s.replace('"slices"','"slices"\n"runtime"\n"strconv"')
s=s.replace('justEnough662 = os.Getenv("LR333_MODE") == "enough"', '''group,err:=strconv.ParseInt(os.Getenv("LR333_GROUP"),10,64)
 if err!=nil {t.Fatal(err)}
 lr333Group=group''')
s=s.replace('justEnough662 = false','lr333Group = 0')
s=s.replace('[]int64{448 << 10, 512 << 10, 3 << 20, 4 << 20}', '[]int64{512 << 10,4 << 20,8 << 20}')
s=s.replace('[]string{"scatter"}','[]string{"scatter","cluster","scanmix"}')
s=s.replace('q := make([]expected, 0, len(names))','q := make([]expected, 0, len(names))')
s=s.replace('hi := lo + 4095','''switch pattern {
                    case "cluster":
                        lo=((i%4)*233021+(i/4%4)*4096+len(d)/3)%(len(d)-4096)
                    case "scanmix":
                        if i%3!=0 {lo=(i*16384+len(d)/8)%(len(d)-4096)} else {lo=(i%5)*88111}
                    }
                    hi := lo + 4095''')
s=s.replace('begin := time.Now()', 'var before,after runtime.MemStats;runtime.ReadMemStats(&before)\n begin := time.Now()')
s=s.replace('post := rs.snapshot()', 'post := rs.snapshot();runtime.ReadMemStats(&after)')
s=s.replace('mode=%s requests=', 'group=%d requests=')
s=s.replace('ns=%d exact=true','ns=%d alloc=%d exact=true')
s=s.replace('os.Getenv("LR333_MODE")','group')
s=s.replace('time.Since(begin).Nanoseconds())','time.Since(begin).Nanoseconds(),after.TotalAlloc-before.TotalAlloc)\n if post.DiskBytes!=p||p>cap {t.Fatalf("physical invariant: charged %d physical %d cap %d",post.DiskBytes,p,cap)}')
Path(argv[2]).write_text(s)
