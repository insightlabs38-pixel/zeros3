from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace("MA2318CleanEqualBudgetSpans","MA2320MixedWorkingSet")
def repl(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
repl('[]string{"4k", "rotated-4k", "bursty"}','[]string{"whole-6","whole-8","whole-10","mixed-6","mixed-8","mixed-10"}')
repl('[]int{100}','[]int{1000}')
repl('for seq := range 5 {','''var working int
                                            var mixed bool
                                            switch kind {
                                            case "whole-6", "mixed-6": working = 6
                                            case "whole-8", "mixed-8": working = 8
                                            case "whole-10", "mixed-10": working = 10
                                            }
                                            mixed = kind[:5] == "mixed"
                                            for seq := range 5 {''')
repl('const count = 48','const count = 48')
repl('chosen := objs[(i*13)%len(objs)]','''readWhole := !mixed || i%2 == 0
                                                    j := i
                                                    if mixed { j /= 2 }
                                                    chosen := objs[j%working]
                                                    if !readWhole { chosen = objs[16+(j*13)%16] }''')
start=s.index('if kind != "whole" {')
end=s.index('t0 := time.Now()',start)
s=s[:start]+'''if !readWhole {
                                                        a := (j * 19661) % (len(want) - 4096)
                                                        req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+4095))
                                                        want = want[a : a+4096]
                                                        wantCode = http.StatusPartialContent
                                                    }
                                                    '''+s[end:]
repl('slices.Sort(latency)','''var wholeLatency, rangeLatency []int64
                                                for i,v := range latency {
                                                    if !mixed || i%2 == 0 { wholeLatency = append(wholeLatency,v) } else { rangeLatency = append(rangeLatency,v) }
                                                }
                                                groupP95 := func(v []int64)int64 {
                                                    if len(v)==0 {return 0}
                                                    slices.Sort(v)
                                                    return v[(len(v)*95+99)/100-1]
                                                }
                                                whole95, range95 := groupP95(wholeLatency),groupP95(rangeLatency)
                                                slices.Sort(latency)''')
repl('MA2318 row','MA2320 row')
repl(' p50=%d p95=%d",',' p50=%d p95=%d whole95=%d range95=%d",')
repl('latency[(count*95+99)/100-1])','latency[(count*95+99)/100-1],whole95,range95)')
Path(sys.argv[2]).write_text(s)
