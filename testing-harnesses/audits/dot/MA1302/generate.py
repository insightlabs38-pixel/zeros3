from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1294/src/ma1294_test.go').read_text()
r=(p.parent/'ma1298/src/ma1298_test.go').read_text()
i=r.index('func ma1298ReferenceSelect(')
j=r.index('func TestMA1298PrunePlanAndReplay',i)
ref=r[i:j]
i=t.index('func ma1294Names(')
t=t[i:].replace('ma1294','ma1302').replace('MA1294ProjectedPruneDirect','MA1302CleanPrunePanel')
a='got := ma1302Select(rows, keep, cut)'
assert t.count(a)==1
t=t.replace(a,'got := selectPruneVersions(rows, keep, cut)').replace('want := selectPruneVersions(rows, keep, cut)','want := ma1298ReferenceSelect(rows, keep, cut)')
t=t.replace('w, e := s.PlanHistoryPrune(lane.o)','w, e := s.ma1298ReferencePlan(lane.o)')
t=t.replace('slot := range 3','slot := range 2').replace('(pair + slot) % 3','(pair + slot) % 2')
a='r, err = s.PlanHistoryPrune(lane.o)'
b='r, err = s.ma1302Plan(lane.o, mode+2)'
assert t.count(a)==1 and t.count(b)==1
t=t.replace(a,'r, err = s.ma1298ReferencePlan(lane.o)').replace(b,a)
header='''package main
import("archive/tar";"compress/gzip";"bytes";"errors";"fmt";"io";"maps";"os";"reflect";"runtime";"slices";"sort";"strings";"testing";"time")
'''
(p/'src/ma1302_test.go').write_text(header+ref+t)
