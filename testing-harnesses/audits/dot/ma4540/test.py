from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3]);probe=sys.argv[3]=="probe"
s=a.read_text().replace('TestMA4538ColdDictionarySource','TestMA4540VerifiedColdDictionarySource').replace('MA4538 delayed=','MA4540 delayed=')
i=s.rfind('\n',0,s.index('ma4538Observe = func(packDictKey)'))
j=s.rfind('\n',0,s.index('const readers',i))
s=s[:i]+'\n'+('''		ma4540Observe = func(packDictKey)error{
			count.Add(1)
			if hold { time.Sleep(3*time.Millisecond) }
			return nil
		}
		defer func(){ma4540Observe=nil}()
''' if probe else '')+s[j:]
i=s.rfind('\n',0,s.index('if fetched < 2'))
j=s.rfind('\n',0,s.index('t.Logf("MA4540 delayed',i))
s=s[:i]+'\n'+('''		if fetched!=2||count.Load()!=fetched{t.Fatal("verified source was not shared",fetched,count.Load())}
''' if probe else '')+s[j:]
if probe:
    i=s.rfind('\n}')
    s=s[:i]+'''
	// Repeat with independent pack identities and a deterministic actual
	// follower join while the first test-only source returns one transient error.
	packDicts.Lock()
	keep:=packDicts.order[:0]
	for _,k:=range packDicts.order{
		if k.path==st.packs[out[0].idx].path||k.path==st.packs[out[1].idx].path{delete(packDicts.m,k)}else{keep=append(keep,k)}
	}
	clear(packDicts.order[len(keep):]);packDicts.order=keep;packDicts.Unlock()
	started,release,joined:=make(chan struct{}),make(chan struct{}),make(chan struct{})
	var first atomic.Bool
	temporary:=fmt.Errorf("transient dictionary read")
	ma4540Observe=func(k packDictKey)error{
		if k.sha==out[0].d.sha&&first.CompareAndSwap(false,true){
			close(started);<-release;return temporary
		}
		return nil
	}
	ma4540Join=func(k packDictKey){if k.sha==out[0].d.sha{close(joined)}}
	defer func(){ma4540Observe=nil;ma4540Join=nil}()
	load:=func(j int,x chan error){
		f:=out[j];d,e:=st.dictFor(f.idx)(f.d.sha)
		if e==nil&&(d.model==nil||!bytes.Equal(d.data,f.d.data)){e=fmt.Errorf("retry did not verify dictionary")}
		x<-e
	}
	a,z,b:=make(chan error,1),make(chan error,1),make(chan error,1)
	unblocked:=false
	defer func(){if !unblocked{close(release)}}()
	go load(0,a)
	select{case <-started:case <-time.After(2*time.Second):t.Fatal("leader did not enter")}
	go load(0,b)
	select{case <-joined:case <-time.After(2*time.Second):t.Fatal("follower did not join")}
	go load(1,z)
	select{case e:=<-z:ok4538(t,e);case <-time.After(2*time.Second):t.Fatal("unrelated identity waited")}
	close(release);unblocked=true
	if e:=<-a;e!=temporary{t.Fatal("leader error misreported",e)}
	ok4538(t,<-b)
	_,e=st.dictFor(out[0].idx)(out[0].d.sha);ok4538(t,e)
	t.Log("MA4540 unrelated_key_unblocked=true transient_leader_error_preserved=true follower_verified_retry=true")
'''+s[i:]
else:
    s=s.replace('"time"\n','')
b.write_text(s)
