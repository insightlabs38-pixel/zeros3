from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(path string)')
z=s.index('// spanReadable',a)
f=s[a:z].replace(' *remoteReadIndex {',' (ri *remoteReadIndex) {',1)
needle='''	c.Unlock()
	f, err := os.Open(path)'''
assert f.count(needle)==1
f=f.replace(needle,''' if ma1235Mode.Load(){
  if flight:=ma1235Flights[k];flight!=nil{
   ma1235Joined.Add(1)
   c.Unlock()
   <-flight.done
   return flight.ri
  }
  flight:=&ma1235Flight{done:make(chan struct{})}
  ma1235Flights[k]=flight
  defer func(){
    c.Lock()
    flight.ri=ri
    delete(ma1235Flights,k)
    close(flight.done)
    c.Unlock()
  }()
 }
 c.Unlock()
 ma1235Opened.Add(1)
 if d:=ma1235Delay.Load();d!=0{time.Sleep(time.Duration(d))}
 f, err := os.Open(path)''')
needle='''	ri, err := parseRemoteReadIndex(buf)'''
assert f.count(needle)==1
f=f.replace(needle,''' ma1235Read.Add(int64(len(buf)))
 ma1235Parsed.Add(1)
 ri, err = parseRemoteReadIndex(buf)''')
p.write_text(s[:a]+f+s[z:])
