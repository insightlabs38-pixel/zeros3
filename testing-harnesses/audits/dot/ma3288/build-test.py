from pathlib import Path
import sys
a,b,fixture,dest=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("\tma3282DeferredDoor.Store(change)\n\tdefer ma3282DeferredDoor.Store(false)\n","")
assert "ma3282DeferredDoor" not in s
s=s.replace("var active atomic.Bool","var active, injected atomic.Bool")
flag="calls.Add(1)"
assert s.count(flag)==1
s=s.replace(flag,flag+"""
        if delay<0 && injected.CompareAndSwap(false,true){
            w.WriteHeader(503)
            return
        }
""")
flag='active.Store(false)'
assert s.count(flag)==1
s=s.replace(flag,flag+'\nif delay<0 && !injected.Load(){ t.Fatal("transient fixture did not exercise the origin") }')
i=s.index("func TestMA3284NaturalSignedRangeReplay")
s=s[:i]+'''
func TestMA3288StandaloneSignedReplay(t *testing.T){
    t.Run("transient origin 503",func(t *testing.T){ma3284Replay(t,"cohort",-time.Millisecond,true)})
    for _,shape:=range []string{"cohort","two-spans","serial","spread"}{
        for _,delay:=range []time.Duration{0,8*time.Millisecond}{
            t.Run(fmt.Sprintf("%s/%s",shape,delay),func(t *testing.T){ma3284Replay(t,shape,delay,true)})
        }
    }
}
type ma3282WriteCounter struct{
    http.ResponseWriter
    bytes int64
}
func(c *ma3282WriteCounter) Write(b []byte)(int,error){
    n,e:=c.ResponseWriter.Write(b)
    c.bytes+=int64(n)
    return n,e
}
func(c *ma3282WriteCounter) Unwrap()http.ResponseWriter{return c.ResponseWriter}
'''
dest.write_text(s)
t=b.read_text()
i=t.index("type ma3275Target")
j=t.index("func TestMA3275SignedOffloadedRangeCohort")
fixture.write_text('package main\nimport ("sort";"testing")\n'+t[i:j])
