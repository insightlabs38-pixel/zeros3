from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index('func (c *remoteDiskCache) get(');b=s.index('// Scratch stays',a)
f=s[a:b].replace('func (c *remoteDiskCache) get(','''var ma201Scratch = sync.Pool{New:func()any{b:=make([]byte,remotePageBytes+8);return &b}}

func (c *remoteDiskCache) get(''',1)
f=f.replace('''	f, fh := c.file(name, false)''','''	return c.ma201Get(name,idx,n,0,nil)
}

func (c *remoteDiskCache) ma201Get(name string, idx int64, n,mode int, scratch *[]byte) ([]byte, bool) {
	f, fh := c.file(name, false)''',1)
f=f.replace('''	buf := make([]byte, n+8)''','''	var buf []byte
	if mode==1 && int64(n)==remotePageBytes {
		p:=ma201Scratch.Get().(*[]byte)
		buf=(*p)[:n+8]
		defer func(){if buf!=nil {ma201Scratch.Put(p)}}()
	} else if mode==2 && int64(n)==remotePageBytes {
		if *scratch==nil{*scratch=make([]byte,n+8)}
		buf=*scratch
	} else {
		buf=make([]byte,n+8)
	}''',1)
f=f.replace('''	return buf[:n:n], true''','''	out:=buf[:n:n]
	buf=nil
	if mode==2 && int64(n)==remotePageBytes {*scratch=nil}
	return out,true''',1)
assert f!=s[a:b];p.write_text(s[:a]+f+s[b:])
