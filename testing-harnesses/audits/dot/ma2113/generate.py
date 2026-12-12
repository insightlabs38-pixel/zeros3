from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func journalBlockHashesN(');b=s.index('// journalLastCRC',a)
q=s[a:b]
old='todo := make(chan int, len(out))'
assert q.count(old)==1
q=q.replace(old,'''pending := len(out) - reuse
    if pending == 0 {
        return out, nil
    }
    // Bound scratch by bytes that can actually be read. A partial
    // final block can continue from the sealed SHA state.
    bufBytes := min(int64(1<<20), block)
    if pending == 1 {
        off := int64(reuse) * block
        if tail != nil && off <= tailAt && tailAt <= to {
            off = tailAt
        }
        bufBytes = min(bufBytes, to-off)
    }
    todo := make(chan int, pending)''')
old='min(runtime.GOMAXPROCS(0), 8, max(len(out)-reuse, 1))'
assert q.count(old)==1
q=q.replace(old,'min(runtime.GOMAXPROCS(0), 8, pending)')
old='buf := make([]byte, 1<<20)'
assert q.count(old)==1
q=q.replace(old,'buf := make([]byte, max(1, bufBytes))')
p.write_text(s[:a]+q+s[b:])
