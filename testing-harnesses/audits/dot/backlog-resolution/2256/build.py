from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
ref=Path(sys.argv[3]).read_text()
a=base.index('func (c *streamStateClient) merge(');b=base.index('// ---- reading ----',a)
stock=base[a:b].replace('func (c *streamStateClient) merge(', 'func (c *streamStateClient) mergeStock2256(',1)
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"context")\n'+stock)
r=ref[ref.index('type mergeSource2246 struct'):ref.index('func mergeBounded2246(')]
r=r.replace('mergeSource2246','stateMergeSource').replace('openMergeSource2246','openStateMergeSource')
# Avoid retaining stale block references through the slice capacity.
r=r.replace('s.ents, s.at = s.ents[:0], 0','clear(s.ents)\n        s.ents, s.at = s.ents[:0], 0')
r=r.replace('fmt.Sprintf("%x", s.h.Sum(nil))', 'hex.EncodeToString(s.h.Sum(nil))')
old=base[a:b]
def sub(x,y):
 global old
 assert old.count(x)==1,(x,old.count(x))
 old=old.replace(x,y)
sub('''\t\tat   int
\t}''','''        at int
        bounded *stateMergeSource
    }''')
sub('''\tsrcs := make([]*src, len(runs))
\tfor i, r := range runs {
\t\tix, b, err := c.whole(ctx, r)''','''    const group = int64(4 << 20)
    var total int64
    for _, r := range runs {
        if r.Size >= (32<<20)-total { total = 32<<20; break }
        if r.Size > 0 { total += r.Size }
    }
    srcs := make([]*src, len(runs))
    for i, r := range runs {
        if total >= 32<<20 && r.Size >= 8<<20 {
            x, err := openStateMergeSource(ctx,c,r,group)
            if err != nil { return stateRun{},err }
            srcs[i] = &src{bounded:x}
            continue
        }
        ix, b, err := c.whole(ctx, r)''')
sub('''\tnext := func(s *src) ([]byte, []byte, error) { // the entry at s, loading blocks in turn
\t\tfor''','''    next := func(s *src) ([]byte, []byte, error) { // the entry at s, loading blocks in turn
        if s.bounded != nil { return s.bounded.next() }
        for''')
sub('''\t\t\tif k, v, _ := next(s); k != nil && bytes.Equal(k, low) {''','''            k,v,err := next(s)
            if err != nil { return stateRun{},err }
            if k != nil && bytes.Equal(k, low) {''')
sub('''\t\t\t\ts.at++
\t\t\t}''','''                if s.bounded != nil { s.bounded.at++ } else { s.at++ }
            }''')
(d/'candidate.go').write_text(base[:a]+r+old+base[b:])
# Reuse two actual reference workloads but compare isolated original merge with qualified native auto path.
large=ref[ref.index('func TestBacklogBoundedStateMerge2246('):]
smallref=Path(sys.argv[4]).read_text()
small=smallref[smallref.index('func TestBacklogBoundedStateMerge2241('):]
def adapt(s,oldnum,newname,n,large):
 s=s.replace('TestBacklogBoundedStateMerge'+oldnum,newname)
 s=s.replace('mergeBounded'+oldnum+'(ctx, control, sp, []stateRun{bad}, 99, 512<<10)','control.merge(ctx,sp,[]stateRun{bad,runs[1],runs[2]},99)')
 # Both arms use the same actual native data; bad source tested at native dispatch.
 s=s.replace('for j := 0; j < '+str(n)+'; j++ {','for j := 0; j < 2; j++ {').replace('(rep + j) % '+str(n),'(rep+j)%2')
 s=s.replace('r, e = c.merge(ctx, sp, runs, 10)','r, e = c.mergeStock2256(ctx, sp, runs, 10)')
 import re
 s,nsub=re.subn(r'r, e = mergeBounded'+oldnum+r'\(ctx, c, sp, runs, 10, \[\]int64\{[^}]+\}\[arm\]\)', 'r,e=c.merge(ctx,sp,runs,10)',s)
 assert nsub==1
 # A small dispatch must retain exact request count; large tested branch must actually use windows.
 s=s.replace('elapsed := time.Since(start)','elapsed := time.Since(start)\n                        if arm==1 && e==nil {\n'+('if c.stats.Requests<=4 {t.Fatal("large dispatcher did not use bounded windows",c.stats)}' if large else 'if c.stats.Requests!=4 {t.Fatal("small dispatcher changed requests",c.stats)}')+'\n}')
 return s
t='''package main
import ("bufio";"bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"runtime";"sync";"testing";"time")
'''
t+=adapt(large,'2246','TestBacklogNativeLargeMerge2256',3,True)+'\n'+adapt(small,'2241','TestBacklogNativeSmallMerge2256',4,False)
(d/'regression_test.go').write_text(t)
