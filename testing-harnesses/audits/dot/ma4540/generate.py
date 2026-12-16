from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
s=a.read_text()
head=s.index('// packDicts caches')
i=s.index('func (st *packState) dictFor(',head)
j=s.index('// readNativeDict',i)
prefix=s[head:i]
key='order []packDictKey'
assert prefix.count(key)==1
prefix=prefix.replace(key,key+'\n active map[packDictKey]*packDictFlight')
prefix+='''type packDictFlight struct{
	done chan struct{}
	value packDictValue
}

func cachePackDictLocked(k packDictKey,d packDictValue){
	if _,ok:=packDicts.m[k];ok{return}
	if len(packDicts.order)>=packDictCacheEntries{
		delete(packDicts.m,packDicts.order[0])
		packDicts.order[0]=packDictKey{}
		packDicts.order=packDicts.order[1:]
	}
	packDicts.m[k],packDicts.order=d,append(packDicts.order,k)
}

'''
# Unchanged verified cold source logic is detached from the lifecycle lock.
old=s[i:j]
l=old.index('\t\tvar err error')
r=old.index('\t\tpackDicts.Lock()',l)
read=old[l:r]
if len(sys.argv)>3 and sys.argv[3]=='probe':
 prefix+='var ma4540Observe func(packDictKey) error\nvar ma4540Join func(packDictKey)\n\n'
 read='\tif ma4540Observe!=nil{if e:=ma4540Observe(k);e!=nil{return packDictValue{},e}}\n'+read
s=s[:head]+prefix+'''
func (st *packState) dictFor(i int32) packDictFunc {
	return func(sha [32]byte) (packDictValue,error){
		if int(i)>=len(st.packs){return packDictValue{},fmt.Errorf("pack: locator is from a replaced pack set")}
		k:=packDictKey{st.packs[i].path,sha}
		packDicts.Lock()
		if d,ok:=packDicts.m[k];ok{
			packDicts.Unlock()
			return d,nil
		}
		if f:=packDicts.active[k];f!=nil{
			packDicts.Unlock()
			<-f.done
			if f.value.data!=nil{return f.value,nil}
			// Verification or I/O failed for the leader. Keep the old ability
			// for this caller to try its own read instead of caching a failure.
			return st.loadAndCachePackDict(i,k)
		}
		// Bound temporary coordination independently of retained entries.
		if len(packDicts.active)>=packDictCacheEntries{
			packDicts.Unlock()
			return st.loadAndCachePackDict(i,k)
		}
		f:=&packDictFlight{done:make(chan struct{})}
		if packDicts.active==nil{packDicts.active=make(map[packDictKey]*packDictFlight)}
		packDicts.active[k]=f
		packDicts.Unlock()
		var d packDictValue
		var e error
		defer func(){
			packDicts.Lock()
			if e==nil && d.data!=nil{
				f.value=d
				cachePackDictLocked(k,d)
			}
			delete(packDicts.active,k)
			close(f.done)
			packDicts.Unlock()
		}()
		d,e=st.readPackDict(i,k)
		return d,e
	}
}

func(st *packState) loadAndCachePackDict(i int32,k packDictKey)(packDictValue,error){
	d,e:=st.readPackDict(i,k)
	if e==nil{
		packDicts.Lock();cachePackDictLocked(k,d);packDicts.Unlock()
	}
	return d,e
}

func(st *packState) readPackDict(i int32,k packDictKey)(packDictValue,error){
	sha:=k.sha
	var d packDictValue
'''+read+'''
	return d,nil
}

'''+s[j:]
if len(sys.argv)>3 and sys.argv[3]=="probe":
 s=s.replace("\t\t\t<-f.done", "\t\t\tif ma4540Join!=nil{ma4540Join(k)}\n\t\t\t<-f.done",1)
b.write_text(s)
