from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("MA2320MixedWorkingSet","MA2321ReservationSweep").replace("MA2320 row","MA2321 row")
def repl(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
repl('for arm := range 3 {','for arm := range 5 {')
repl('mode := (rep + arm) % 3','mode := (rep*2 + arm) % 5')
repl('if mode == 1 {\n\t\t\t\t\t\t\t\tbudget = 256 << 10\n\t\t\t\t\t\t\t}', '''switch mode {
                            case 1: budget=256<<10
                            case 3: budget=128<<10
                            case 4: budget=64<<10
                            }''')
repl('ma2318Enabled.Store(held)','ma2318Enabled.Store(held)\n                            ma2321Reservation.Store(budget)')
repl('[]string{"whole-6","whole-8","whole-10","mixed-6","mixed-8","mixed-10"}','[]string{"same","bursty","mixed-8","whole-8"}')
repl('mixed = kind[:5] == "mixed"','mixed = kind == "mixed-8"')
repl('readWhole := !mixed || i%2 == 0','readWhole := kind == "whole-8" || mixed && i%2 == 0')
repl('chosen := objs[j%working]','chosen := objs[(j*13)%32]\n                                                if working > 0 { chosen=objs[j%working] }')
repl('if !readWhole { chosen = objs[16+(j*13)%16] }','if mixed && !readWhole { chosen = objs[16+(j*13)%16] }')
repl('wantCode := http.StatusOK','wantCode := http.StatusOK\n                                                wantRange := ""')
repl('a := (j * 19661) % (len(want) - 4096)','''a := (j * 19661) % (len(want) - 4096)
                                                        if kind=="bursty" && j%2==1 { a=(a+seq*40973)%(len(want)-4096) }
                                                        wantRange=fmt.Sprintf("bytes %d-%d/%d",a,a+4095,len(want))''')
repl('resp.StatusCode != wantCode || !bytes.Equal','resp.StatusCode != wantCode || resp.Header.Get("Content-Range") != wantRange || !bytes.Equal')
repl('if !mixed || i%2 == 0 { wholeLatency','if kind == "whole-8" || mixed && i%2 == 0 { wholeLatency')
repl('range95)', 'range95)\n                                                cstats:=ss.ccache.stats()\n                                                t.Logf("MA2321 chunk source=%s rep=%d mode=%d total=%d seq=%d kind=%s bytes=%d hits=%d admits=%d evictions=%d",tarPath,rep,mode,totalBudget,seq,kind,cstats.Bytes,cstats.Hits,cstats.Admits,cstats.Evictions)')
Path(sys.argv[2]).write_text(s)
