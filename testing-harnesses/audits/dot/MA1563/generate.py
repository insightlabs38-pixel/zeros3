from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(')
b=s.index('// spanReadable reports',a)
t=s[a:b]
q='\tc.Unlock()\n\tf, err := os.Open(path)'
assert t.count(q)==1
t=t.replace(q,'\tc.Unlock()\n\tma1563IndexLoads.Add(1)\n\tf, err := os.Open(path)')
p.write_text(s[:a]+'var ma1563IndexLoads atomic.Int64\n\n'+t+s[b:])
