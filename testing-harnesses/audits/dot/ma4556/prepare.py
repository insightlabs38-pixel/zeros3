from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
mode=sys.argv[3]
s=src.read_text().replace('TestMA4544VerifiedColdIndexWork','TestMA4556CacheKnee')
for name in ('sync','sync/atomic','time'):
 s=s.replace('"'+name+'"\n','')
s=s.replace('len(want.entries)','int(binary.LittleEndian.Uint32(wire[8:12]))')
s=s[:s.index('\tc := &remoteReadIndexes')]
if mode=='compact':
 s=s.replace('"reflect"','"bytes"')
 owned='v.residentBytes()'
 s+='''	measure4556(t,p,through,b,want,wire,"compact")
}
'''
else:
 s=s.replace('"reflect"','"bytes"\n "reflect"')
 owned='v.bytes + int64(cap(v.entries)*int(reflect.TypeFor[remoteReadEntry]().Size()))'
 s+='''	for _,mode:=range []string{"stock","charge-only"}{
		ma4556CorrectCharge = mode=="charge-only"
		measure4556(t,p,through,b,want,wire,mode)
	}
}
'''
s+='''
func measure4556(t *testing.T,p,through string,b *remoteBody,want *remoteReadIndex,wire []byte,mode string){
	t.Helper()
	c:=&remoteReadIndexes
	reset:=func(){
		c.Lock()
		defer c.Unlock()
		c.m=map[remoteReadIndexKey]*remoteReadIndex{}
		clear(c.order);c.order=c.order[:0]
		c.used=0
	}
	defer reset()
	const roster=249
	paths:=make([]string,roster)
	for i:=range paths {
		target:=filepath.Join(p,fmt.Sprintf("stub-%s-%03d",mode,i))
		ok4544(t,os.Link(through,target))
		paths[i]=target
	}
	for _,n:=range []int{199,225,242,249}{
		reset()
		var owned int64
		var hit [3]int
		for pass:=0;pass<3;pass++ {
			for i,path:=range paths[:n]{
				k:=remoteReadIndexKey{path,b.side.ReadIndexSHA256}
				c.Lock()
				isHit:=c.m[k]!=nil
				c.Unlock()
				if isHit{hit[pass]++}
				x:=b.readIndex(path)
				if x==nil{t.Fatal("index failed",mode,i,pass)}
				h:=wire[remoteReadIndexHeader+(i*3)*remoteReadIndexEntry:]
				off:=binary.LittleEndian.Uint64(h)
				a,ok:=want.find(off); z,found:=x.find(off)
				if !ok||!found||z.kind!=a.kind||!bytes.Equal(z.data,a.data){t.Fatal("payload mismatch",mode,i,pass)}
			}
		}
		c.Lock()
		for _,v:=range c.m{
			owned+=OWNED
		}
		charge,live:=c.used,len(c.m)
		c.Unlock()
		bound:=248
		if mode=="charge-only"{bound=202}
		expect:=0
		if n<=bound{expect=n}
		if hit != [3]int{0,expect,expect} || live!=min(n,bound) ||
			charge>remoteReadIndexCacheBytes ||
			(mode!="stock" && owned!=charge) {
			t.Fatal("unexpected knee",mode,n,hit,charge,owned,live)
		}
		t.Logf("MA4556 mode=%s roster=%d hit=%v resident=%d owned=%d charged=%d reread_bytes=%d",mode,n,hit,live,owned,charge,int64(3*n-hit[0]-hit[1]-hit[2])*int64(len(wire)))
	}
}
'''.replace('OWNED',owned)
dst.write_text(s)
