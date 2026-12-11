from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (c *remoteDiskCache) put(')
b=s.index('// drop clears page',a)
t=s[a:b]
x='\tbuf := make([]byte, len(data)+8)'
assert t.count(x)==1
t=t.replace(x,'''	var buf []byte
	if ma1556UsePool && len(data) <= 16<<10 {
		scratch := ma1556WritePool.Get().(*[]byte)
		defer ma1556WritePool.Put(scratch)
		buf = (*scratch)[:len(data)+8]
	} else {
		buf = make([]byte, len(data)+8)
	}''')
s=s[:a]+'''var ma1556UsePool bool
var ma1556WritePool = sync.Pool{New:func() any {
	buf:=make([]byte,(16<<10)+8)
	return &buf
}}

'''+t+s[b:]
p.write_text(s)
