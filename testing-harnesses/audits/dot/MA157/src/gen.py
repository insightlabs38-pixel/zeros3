#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in {'base','rw','share','both'}
a=s.index('var packDicts = struct {')
b=s.index('\ntype packDictKey', a)
i=s.index('func (st *packState) dictFor(',b)
j=s.index('\n// readNativeDict',i)
var=s[a:b]
fn=s[i:j]
def sub(inp,x,y):
    assert inp.count(x)==1,x
    return inp.replace(x,y)
if mode in ('rw','both'):
    var=sub(var,'sync.Mutex','sync.RWMutex')
    fn=sub(fn,'packDicts.Lock()\n\t\td, ok := packDicts.m[k]\n\t\tpackDicts.Unlock()',
        'packDicts.RLock()\n\t\td, ok := packDicts.m[k]\n\t\tpackDicts.RUnlock()')
if mode in ('share','both'):
    # Inflight identity includes the immutable snapshot; existing positive
    # cache identity and ordering are unchanged.
    var=sub(var,'order []packDictKey','order []packDictKey\n\twork map[packDictFlightKey157]*packDictFlight157')
    insert='''
type packDictFlightKey157 struct {
	key packDictKey
	state *packState
}
type packDictFlight157 struct {
	done chan struct{}
	value packDictValue // only a verified success is shared
}
'''
    var+=insert
    anchor='\n\t\tvar err error'
    extra='''
		flightKey:=packDictFlightKey157{k,st}
		packDicts.Lock()
		// The first unlocked lookup is the common positive-cache path.
		if d,ok:=packDicts.m[k];ok {
			packDicts.Unlock()
			return d,nil
		}
		work:=packDicts.work[flightKey]
		if work!=nil {
			packDicts.Unlock()
			<-work.done
			if work.value.data!=nil { return work.value,nil }
			// Preserve a fresh proof on failure, without pinning the error.
		} else if len(packDicts.work)<packDictCacheEntries {
			work=&packDictFlight157{done:make(chan struct{})}
			if packDicts.work==nil {packDicts.work=make(map[packDictFlightKey157]*packDictFlight157)}
			packDicts.work[flightKey]=work
			packDicts.Unlock()
			defer func(){
				packDicts.Lock()
				delete(packDicts.work,flightKey)
				close(work.done)
				packDicts.Unlock()
			}()
		} else {
			packDicts.Unlock()
			work=nil
		}
'''
    fn=sub(fn,anchor,extra+anchor)
    # Followers on a failed flight must not write to the object's value.
    fn=sub(fn,'work:=packDicts.work[flightKey]','work:=packDicts.work[flightKey]\n\t\tvar owner bool')
    fn=sub(fn,'packDicts.work[flightKey]=work','packDicts.work[flightKey]=work\n\t\t\towner=true')
    fn=sub(fn,'packDicts.Unlock()\n\t\treturn d, nil\n\t}\n}',
        'packDicts.Unlock()\n\t\tif owner { work.value=d }\n\t\treturn d, nil\n\t}\n}')
if len(sys.argv)>3 and sys.argv[3]=='study':
    tail=mode.capitalize()
    def rename(x):
        return x.replace('packDicts', 'packDicts'+tail+'157').replace('packDictFlightKey157','packDictFlightKey'+tail+'157').replace('packDictFlight157','packDictFlight'+tail+'157').replace('dictFor(', 'dictFor'+tail+'157(')
    mark='loads'+tail+'157'
    fn=fn.replace('d, err = st.readNativeDict(sha, loc)', mark+'.Add(1); d, err = st.readNativeDict(sha, loc)')
    print('var '+mark+' atomic.Uint64\n'+rename(var)+'\n'+rename(fn))
else:
    sys.stdout.write(s[:a]+var+s[b:i]+fn+s[j:])
