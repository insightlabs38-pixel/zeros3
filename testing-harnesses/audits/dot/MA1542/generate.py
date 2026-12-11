from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
script=r.parent/'ma1541'/'generate.py'
exec(compile(script.read_text(),str(script),"exec"),{"__file__":str(r/'generate.py')})
s=p.read_text()
a=s.index('type remoteLink struct')
b=s.index('// aheadBytes is how far',a)
x=s[a:b]
x=x.replace('busyBytes int64','''busyBytes int64
	ma1542WindowAt time.Time
	ma1542WindowBytes int64
	ma1542Sampled bool
	ma1542Samples int''')
x=x.replace('l.busyFrom, l.busyBytes = time.Now(), 0','''l.busyFrom, l.busyBytes = time.Now(), 0
		if ma1542Periodic {
			l.ma1542WindowAt, l.ma1542WindowBytes, l.ma1542Sampled = l.busyFrom, 0, false
		}''')
x=x.replace('busy := time.Since(l.busyFrom).Seconds()','''if ma1542Periodic && l.ma1542Sampled {
		return
	}
	busy := time.Since(l.busyFrom).Seconds()''')
x+='''var ma1542Periodic bool

func (l *remoteLink) ma1542Progress(n int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ma1542WindowBytes += n
	if l.ma1542WindowBytes < 1<<20 || l.rtt <= 0 {
		return
	}
	now := time.Now()
	seconds := now.Sub(l.ma1542WindowAt).Seconds()
	if seconds < max(.25,4*l.rtt) {
		return
	}
	full := seconds
	if !l.ma1542Sampled {
		full = max(seconds-l.rtt,seconds/4)
	}
	l.bw = ewma(l.bw,float64(l.ma1542WindowBytes)/full)
	l.ma1542WindowAt,l.ma1542WindowBytes,l.ma1542Sampled = now,0,true
	l.ma1542Samples++
}

'''
s=s[:a]+x+s[b:]
s=s.replace('var ma1541Progress func(int64)\n','')
s=s.replace('base io.Reader\n\tpending int64','base io.Reader\n\tlink *remoteLink\n\tpending int64')
s=s.replace('ma1541Progress(m.pending)','m.link.ma1542Progress(m.pending)')
s=s.replace('ma1541Progress != nil','ma1542Periodic')
s=s.replace('ma1541TransferReader{base: body}','ma1541TransferReader{base: body, link: &r.link}')
s=s.replace('ma1541Progress(n)','r.link.ma1542Progress(n)')
p.write_text(s)
