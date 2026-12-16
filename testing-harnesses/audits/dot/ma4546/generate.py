from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3]);s=a.read_text()
head=s.index('// remoteReadIndexes caches parsed read indexes')
i=s.index('func (b *remoteBody) readIndex(',head)
j=s.index('// spanReadable',i)
h=s[head:i]
p='used  int64'
assert h.count(p)==1
h=h.replace(p,p+'\n flights map[remoteReadIndexKey]*remoteIndexFlight')
h+='type remoteIndexFlight struct{ done chan struct{}; value *remoteReadIndex }\nconst remoteReadIndexFlights=64\n\n'
if len(sys.argv)>3 and sys.argv[3]=='probe':
 h+='var ma4546Observe func(remoteReadIndexKey)bool\nvar ma4546Join func(remoteReadIndexKey)\n\n'
orig=s[i:j]
st=orig.index('\tf, err := os.Open(path)')
en=orig.index('\tc.Lock()\n\tdefer c.Unlock()',st)
cold=orig[st:en]
if len(sys.argv)>3 and sys.argv[3]=='probe':
 cold='\tif ma4546Observe!=nil&&!ma4546Observe(k){return nil}\n'+cold
new='''func (b *remoteBody) readIndex(path string) *remoteReadIndex {
	if b.side.ReadIndexBytes == 0 {
		return nil
	}
	k:=remoteReadIndexKey{path,b.side.ReadIndexSHA256}
	c:=&remoteReadIndexes
	c.Lock()
	if ri:=c.m[k];ri!=nil{
		if i:=slices.Index(c.order,k);i>=0{c.order=append(slices.Delete(c.order,i,i+1),k)}
		c.Unlock()
		return ri
	}
	if f:=c.flights[k];f!=nil{
		c.Unlock()
		<-f.done
		if f.value!=nil{return f.value}
		// No shared negative result: independently check a transient stub failure.
		return b.loadAndCacheReadIndex(path,k)
	}
	if len(c.flights)>=remoteReadIndexFlights{
		c.Unlock()
		return b.loadAndCacheReadIndex(path,k)
	}
	if c.flights==nil{c.flights=make(map[remoteReadIndexKey]*remoteIndexFlight)}
	f:=&remoteIndexFlight{done:make(chan struct{})}
	c.flights[k]=f
	c.Unlock()
	var ri *remoteReadIndex
	defer func(){
		c.Lock()
		f.value=ri
		delete(c.flights,k)
		close(f.done)
		c.Unlock()
	}()
	ri=b.loadAndCacheReadIndex(path,k)
	return ri
}

func (b *remoteBody) loadAndCacheReadIndex(path string,k remoteReadIndexKey)*remoteReadIndex{
	ri:=b.loadReadIndex(path,k)
	if ri==nil{return nil}
	c:=&remoteReadIndexes
	c.Lock()
	defer c.Unlock()
	if old:=c.m[k];old!=nil{return old}
	c.m[k],c.order,c.used=ri,append(c.order,k),c.used+ri.bytes
	for c.used>remoteReadIndexCacheBytes && len(c.order)>1{
		v:=c.order[0]
		c.order[0]=remoteReadIndexKey{}
		c.order=c.order[1:]
		c.used-=c.m[v].bytes
		delete(c.m,v)
	}
	return ri
}

func(b *remoteBody) loadReadIndex(path string,k remoteReadIndexKey)*remoteReadIndex {
'''+cold+'''return ri
}

'''
if len(sys.argv)>3 and sys.argv[3]=='probe':
 new=new.replace('\t\t<-f.done','\t\tif ma4546Join!=nil{ma4546Join(k)}\n\t\t<-f.done',1)
b.write_text(s[:head]+h+new+s[j:])
