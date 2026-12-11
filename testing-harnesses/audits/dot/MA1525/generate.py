from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (rs *remoteStore) upload(')
b=s.index('// RemoteRecallReport',a)
t=s[a:b]
t='var ma1525BufferReuse bool\n\n'+t
x='''		slots = make(chan struct{}, remoteUploadParts)
	)
	fail :='''
y='''		slots = make(chan []byte, remoteUploadParts)
	)
	for range remoteUploadParts {
		slots <- nil
	}
	fail :='''
assert t.count(x)==1
t=t.replace(x,y)
x='''		slots <- struct{}{}
		if ctx.Err() != nil {
			<-slots
			break
		}
		buf := make([]byte, min(remotePartBytes, size-int64(i)*remotePartBytes))
		if _, err := io.ReadFull(r, buf); err != nil {
			<-slots
			fail(err)
			break
		}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()'''
y='''		buf := <-slots
		if ctx.Err() != nil {
			slots <- buf
			break
		}
		length := min(remotePartBytes, size-int64(i)*remotePartBytes)
		if cap(buf) < int(length) {
			buf = make([]byte, length)
		} else {
			buf = buf[:length]
		}
		if _, err := io.ReadFull(r, buf); err != nil {
			slots <- buf
			fail(err)
			break
		}
		wg.Add(1)
		go func() {
			defer func() {
				if ma1525BufferReuse {
					slots <- buf
				} else {
					slots <- nil
				}
				wg.Done()
			}()'''
assert t.count(x)==1
t=t.replace(x,y)
p.write_text(s[:a]+t+s[b:])
