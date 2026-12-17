from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace('TestMA4544VerifiedColdIndexWork','testMA4554Compact')
for name in ('sync','sync/atomic','time'):
 s=s.replace('"'+name+'"\n','')
s=s[:s.index('\tc := &remoteReadIndexes')]
s=s.replace('"reflect"','"bytes"')
s=s.replace('func testMA4554Compact(t *testing.T)', 'func testMA4554Compact(t *testing.T, mixed bool)')
s=s.replace('data := make([]byte, 64<<10)','''n:=64<<10
		if mixed { n += (i%4)*(16<<10) }
		data := make([]byte,n)''')
s=s.replace('want, e := parseRemoteReadIndex(wire)','want, e := parseRemoteReadIndex(wire)')
s=s.replace('len(want.entries)','len(want.headers)/remoteReadIndexEntry')
s+='''
	if (want.starts!=nil)!=mixed { t.Fatal("unexpected index geometry",mixed,len(want.starts)) }
	at:=remoteReadIndexHeader+len(entries)*remoteReadIndexEntry
	for i:=range entries{
		h:=wire[remoteReadIndexHeader+i*remoteReadIndexEntry:]
		off:=binary.LittleEndian.Uint64(h)
		n:=int(binary.LittleEndian.Uint32(h[12:]))
		x,found:=want.find(off)
		if !found||x.off!=off||x.kind!=h[8]||!bytes.Equal(x.data,wire[at:at+n])||cap(x.data)!=n {
			t.Fatal("wire parity",mixed,i)
		}
		if _,found:=want.find(off+1); found { t.Fatal("unexpected interior hit",i) }
		at+=n
	}
	if at!=len(wire){t.Fatal("test wire tiling")}
	c:=&remoteReadIndexes
	const offered=280
	defer func(){
		c.Lock()
		defer c.Unlock()
		keep:=c.order[:0]
		for _,k:=range c.order{
			if filepath.Dir(k.path)==p{
				c.used-=c.m[k].residentBytes()
				delete(c.m,k)
			}else{keep=append(keep,k)}
		}
		clear(c.order[len(keep):]);c.order=keep
	}()
	paths:=make([]string,offered)
	for i:=range paths{
		target:=filepath.Join(p,fmt.Sprintf("stub-%03d",i))
		ok4544(t,os.Link(through,target))
		paths[i]=target
		got:=b.readIndex(target)
		if got==nil||got.bytes!=want.bytes||got.residentBytes()!=want.residentBytes(){t.Fatal("read index size",i)}
	}
	var wireBytes,owned int64
	live:=0
	c.Lock()
	for k,v:=range c.m {
		if filepath.Dir(k.path)==p {
			live++
			wireBytes+=v.bytes
			owned+=v.residentBytes()
		}
	}
	charged:=c.used
	first:=c.m[remoteReadIndexKey{paths[0],b.side.ReadIndexSHA256}]!=nil
	last:=c.m[remoteReadIndexKey{paths[len(paths)-1],b.side.ReadIndexSHA256}]!=nil
	c.Unlock()
	if !last||first||owned!=charged||owned>remoteReadIndexCacheBytes||int64(live)!=remoteReadIndexCacheBytes/want.residentBytes(){
		t.Fatal("retained budget",owned,charged,live,first,last)
	}
	t.Logf("MA4554 mixed=%t exact_entries=%d offered=%d retained=%d wire=%d owned=%d aux_per_index=%d",mixed,len(entries),offered,live,wireBytes,owned,want.residentBytes()-want.bytes)
}
func TestMA4554CompactNative(t *testing.T){
	t.Run("uniform",func(t *testing.T){testMA4554Compact(t,false)})
	t.Run("mixed",func(t *testing.T){testMA4554Compact(t,true)})
}
'''
dst.write_text(s)
