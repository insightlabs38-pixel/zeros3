from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr505/src/zeros3.go').read_text().replace('lr505','ma1471')
a=s.index('func (st *packState) dictFor(')
b=s.index('\n// readNativeDict',a)
x=s[a:b]
h='return func(sha [32]byte) (packDictValue, error) {'
assert x.count(h)==1
x=x.replace(h,'return func(sha [32]byte) (answer packDictValue, retErr error) {',1)
i='''if ok {
			return d, nil
		}
		var err error'''
assert x.count(i)==1
x=x.replace(i,'''if ok {
			return d, nil
		}
        if ma1471Shared && st.packs[i].presetDict {
           ma1471Flight.Lock()
           packDicts.Lock()
           cached, ok := packDicts.m[k]
           packDicts.Unlock()
           if ok {
             ma1471Flight.Unlock()
             return cached,nil
           }
           if f:=ma1471Flight.m[k];f!=nil {
             ma1471Flight.Unlock()
             <-f.done
             if f.err==nil{return f.value,nil}
             // Do not force a previously failing read onto other callers.
             // Each may still run its original independently verified read.
           }else if len(ma1471Flight.m)<64{
             f:=&ma1471FlightEntry{done:make(chan struct{})}
             ma1471Flight.m[k]=f
             ma1471Flight.Unlock()
             defer func(){
               ma1471Flight.Lock()
               f.value,f.err=answer,retErr
               delete(ma1471Flight.m,k)
               close(f.done)
               ma1471Flight.Unlock()
             }()
           }else{
             ma1471Flight.Unlock()
           }
        }
		var err error''')
s=s[:a]+'''
var ma1471Shared bool
type ma1471FlightEntry struct{
 done chan struct{}
 value packDictValue
 err error
}
var ma1471Flight=struct{
 sync.Mutex
 m map[packDictKey]*ma1471FlightEntry
}{m:make(map[packDictKey]*ma1471FlightEntry)}

'''+x+s[b:]
a='func packDictCopy(path string, sha [32]byte) (packDictValue, error) {'
assert s.count(a)==1
s=s.replace(a,'var ma1471Load func()\n\n'+a+'\n if ma1471Load!=nil{ma1471Load()}')
(p/'src/zeros3.go').write_text(s)
