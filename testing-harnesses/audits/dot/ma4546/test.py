from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3]);probe=sys.argv[3]=='probe'
s=a.read_text().replace('TestMA4544VerifiedColdIndexWork','TestMA4546VerifiedFlight').replace('MA4544 delayed=','MA4546 delayed=')
s=s.replace('var loads atomic.Int64','var loads atomic.Int64\n var resetExisting func()') if probe else s
s=s.replace('reset()\n\t\tdefer reset()','resetExisting=reset\n reset()\n defer reset()') if probe else s
i=s.rfind('\n',0,s.index('ma4544Observed = func('))
j=s.rfind('\n',0,s.index('start := make(chan struct{})',i))
s=s[:i]+'\n'+('''ma4546Observe=func(remoteReadIndexKey)bool{
    loads.Add(1);if delayed{time.Sleep(4*time.Millisecond)};return true
}
''' if probe else '')+s[j:]
s=s.replace('ma4544Observed = nil','ma4546Observe=nil' if probe else '')
s=s.replace(' || before < 1 || before > n',' || before != 1' if probe else '')
if probe:
    i=s.rfind('\n}')
    s=s[:i]+'''
    resetExisting()
    second:=filepath.Join(p,"independent.stub")
    ok4544(t,os.WriteFile(second,append(head[:],wire...),0600))
    defer func(){
        c.Lock()
        k:=remoteReadIndexKey{path:second,sha:b.side.ReadIndexSHA256}
        if r:=c.m[k];r!=nil{c.used-=r.bytes;delete(c.m,k)}
        keep:=c.order[:0];for _,x:=range c.order{if x!=k{keep=append(keep,x)}};clear(c.order[len(keep):]);c.order=keep
        c.Unlock()
    }()
    started,released,joined:=make(chan struct{}),make(chan struct{}),make(chan struct{})
    var once atomic.Bool
    ma4546Observe=func(k remoteReadIndexKey)bool{
        if k.path==through&&once.CompareAndSwap(false,true){
            close(started);<-released;return false
        }
        return true
    }
    ma4546Join=func(k remoteReadIndexKey){if k.path==through{close(joined)}}
    defer func(){ma4546Observe=nil;ma4546Join=nil}()
    unblocked:=false
    defer func(){if !unblocked{close(released)}}()
    a,z,q:=make(chan *remoteReadIndex,1),make(chan *remoteReadIndex,1),make(chan *remoteReadIndex,1)
    go func(){a<-b.readIndex(through)}()
    select{case <-started:case <-time.After(2*time.Second):t.Fatal("leader source not entered")}
    go func(){q<-b.readIndex(through)}()
    select{case <-joined:case <-time.After(2*time.Second):t.Fatal("follower did not join")}
    go func(){z<-b.readIndex(second)}()
    select{
    case x:=<-z:if x==nil||!reflect.DeepEqual(x.entries,want.entries){t.Fatal("unrelated load differs")}
    case <-time.After(2*time.Second):t.Fatal("unrelated verified index was blocked")
    }
    close(released);unblocked=true
    if x:=<-a;x!=nil{t.Fatal("leader unexpectedly recovered")}
    if x:=<-q;x==nil||!reflect.DeepEqual(x.entries,want.entries){t.Fatal("follower did not retry verified source")}
    t.Log("MA4546 unrelated_verified=true transient_leader_nil=true follower_verified_retry=true")
'''+s[i:]
else:
    s=s.replace('"time"\n','')
b.write_text(s)
