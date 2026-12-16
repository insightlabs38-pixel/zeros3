from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4544VerifiedColdIndexWork','TestMA4548NativeIndexBudget')
for name in ('sync','sync/atomic','time'):
 s=s.replace('"'+name+'"\n','')
i=s.index('\tc := &remoteReadIndexes')
s=s[:i]+'''	c := &remoteReadIndexes
	defer func(){
		c.Lock()
		defer c.Unlock()
		keep:=c.order[:0]
		for _,k:=range c.order{
			if filepath.Dir(k.path)==p{
				c.used-=c.m[k].bytes;delete(c.m,k)
			}else{keep=append(keep,k)}
		}
		clear(c.order[len(keep):]);c.order=keep
	}()
	const offered=280
	paths:=make([]string,offered)
	for i:=range paths{
		target:=filepath.Join(p,fmt.Sprintf("stub-%03d",i))
		ok4544(t,os.Link(through,target))
		paths[i]=target
		got:=b.readIndex(target)
		if got==nil||len(got.entries)!=len(want.entries){t.Fatal("read index size",i)}
	}
	live:=0
	var wireBytes,entriesBytes int64
	c.Lock()
	for k,x:=range c.m{
		if filepath.Dir(k.path)==p{
			live++;wireBytes+=x.bytes
			entriesBytes+=int64(cap(x.entries))*int64(reflect.TypeFor[remoteReadEntry]().Size())
		}
	}
	charged:=c.used
	first:=c.m[remoteReadIndexKey{paths[0],b.side.ReadIndexSHA256}]!=nil
	last:=c.m[remoteReadIndexKey{paths[len(paths)-1],b.side.ReadIndexSHA256}]!=nil
	c.Unlock()
	if !last||first||wireBytes!=charged||charged>remoteReadIndexCacheBytes||wireBytes+entriesBytes<=remoteReadIndexCacheBytes{
		t.Fatal("actual index budget witness",charged,wireBytes,entriesBytes,first,last)
	}
	t.Logf("MA4548 offered=%d retained=%d charged=%d entry_slice=%d retained_lower_bound=%d",offered,live,charged,entriesBytes,wireBytes+entriesBytes)
}
'''
b.write_text(s)
