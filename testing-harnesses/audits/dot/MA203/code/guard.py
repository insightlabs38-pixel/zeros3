from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *remoteStore) fill(');b=s.index('// readAt reads',a)
f=s[a:b]
f=f.replace('var wg sync.WaitGroup\n\t','',1)
i=f.index('\tfor lo := 0; lo < len(owned); {');j=f.index('\t\t// owned',i)
constloop=f[i:j]
f=f[:i]+'''	if len(owned)==0 {return}
	firstOwned:=owned[0]
	if int64(len(owned))<=maxPages && owned[len(owned)-1]-firstOwned+1==int64(len(owned)) {
		lo:=firstOwned-first
		r.fillRun(key,size,name,pages[lo:lo+int64(len(owned))])
		return
	}
	var wg sync.WaitGroup
'''+constloop+'''		startPage:=owned[lo]-first
		run:=pages[startPage:startPage+int64(hi-lo)]
		wg.Go(func(){ r.fillRun(key,size,name,run) })
		lo=hi
	}
	wg.Wait()
}

// fillRun publishes the supplied consecutive, owned pages as the ranged
// response arrives. Multiple runs are still independently scheduled.
func (r *remoteStore) fillRun(key string,size int64,name string,run []*remotePage) {
	dst:=make([][]byte,len(run))
	for i,p:=range run {
		start:=p.k.idx*remotePageBytes
		p.data=make([]byte,min(remotePageBytes,size-start))
		dst[i]=p.data
	}
	done:=0
	err:=r.getInto(context.Background(),key,size,run[0].k.idx*remotePageBytes,dst,func(i int){
		if name!="" {r.disk.put(name,run[i].k.idx,run[i].data)}
		r.settle(run[i:i+1],nil)
		done=i+1
	})
	if done<len(run) {
		r.settle(run[done:],cmp.Or(err,errors.New("remote: range ended early")))
	}
}

'''
p.write_text(s[:a]+f+s[b:])
