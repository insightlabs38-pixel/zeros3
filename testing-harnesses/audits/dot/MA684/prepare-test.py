from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA677','MA684')
s=s.replace('"testing"','"testing"\n"sync"')
a='''\tpoolRead676 = os.Getenv("MA684_MODE") == "pooled"
\tpoolPlan670 = poolRead676
\tdefer func() { poolRead676 = false; poolPlan670 = false }()
'''
assert s.count(a)==1
s=s.replace(a,'')
a='const rounds = 8'
assert s.count(a)==1
s=s.replace(a,'''const rounds = 8
 var stampMu sync.Mutex
 var calls,writes,dup,gets,distinct int
 var seen map[string]bool
 mode:=os.Getenv("MA684_MODE")
 testPlanStamp684=func(p string,at time.Time,hit bool)error{
    stampMu.Lock()
    defer stampMu.Unlock()
    calls++
    if hit {gets++}
    if seen[p]{dup++}
    if mode=="skip-get"&&hit {return nil}
    if mode=="skip-repeat"&&hit&&seen[p]{return nil}
    writes++
    err:=os.Chtimes(p,at,at)
    if err==nil{seen[p]=true}
    return err
 }
 defer func(){testPlanStamp684=nil}()
''')
s=s.replace('for range rounds {','for range rounds {\n seen=map[string]bool{}')
s=s.replace('ns += time.Since(start).Nanoseconds()','ns += time.Since(start).Nanoseconds()\n distinct+=len(seen)')
s=s.replace('alloc=%d objects=%d ns=%d exact=true','alloc=%d objects=%d ns=%d stamp_calls=%d actual_stamp_calls=%d read_stamp_calls=%d duplicates=%d distinct_success_per_pass_sum=%d exact=true')
s=s.replace('alloc, nalloc, ns)','alloc, nalloc, ns,calls,writes,gets,dup,distinct)')
Path(argv[2]).write_text(s)
