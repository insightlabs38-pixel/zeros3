from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2326TwoChoiceRangeSweep','MA2327RangePhaseShift').replace('MA2326 row','MA2327 row').replace('MA2326 chunk','MA2327 chunk')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('[]string{"same","bursty","mixed-8","whole-8"}','[]string{"whole-8"}')
repl('for seq := range 5 {','''for seq := range 12 {
                                                phase:=seq/3
                                                readWhole:=phase%2==0''')
repl('readWhole := kind == "whole-8" || mixed && i%2 == 0','')
a=s.index('chosen := objs[(j*13)%32]');z=s.index('want := chosen.body',a)
s=s[:a]+'''chosen:=objs[(j*13)%32]
                                                    if readWhole {
                                                        chosen=objs[j%working+(phase/2)*8]
                                                    }
                                                    '''+s[z:]
repl('if kind == "whole-8" || mixed && i%2 == 0 { wholeLatency','if readWhole { wholeLatency')
repl("for i,v := range latency {","for _,v := range latency {")
repl('kind=%s requests=%d gets=', 'kind=%s phase=%d requests=%d gets=')
repl('seq,rate,workers,kind,count,','seq,rate,workers,kind,phase,count,')
Path(sys.argv[2]).write_text(s)
