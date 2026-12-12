from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func journalBlockHashesN(');b=s.index('// journalLastCRC',a)
q=s[a:b]
old='todo := make(chan int, len(out))'
assert q.count(old)==1
q=q.replace(old,'''mode := ma2109Mode.Load()
    if mode&1!=0 && reuse==len(out) {
        return out,nil
    }
    pending:=len(out)
    if mode&2!=0 && mode&4==0 { pending-=reuse }
    todo := make(chan int, pending)''')
old='buf := make([]byte, 1<<20)'
assert q.count(old)==1
q=q.replace(old,'''capacity:=int64(1<<20)
            if mode&2!=0 {
                capacity=min(capacity,block)
                if reuse==len(out)-1 {
                    off:=int64(reuse)*block
                    if tail!=nil && off<=tailAt && tailAt<=to {off=tailAt}
                    capacity=min(capacity,to-off)
                }
                capacity=max(1,capacity)
            }
            buf := make([]byte, capacity)''')
p.write_text(s[:a]+'var ma2109Mode atomic.Int32\n\n'+q+s[b:])
