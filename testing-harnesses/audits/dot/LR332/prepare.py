from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	fmt.Printf("F25CHECK\\treads=%d\\texact=%d\\tverify_deep=ok\\theap_sys=%d\\n", nread, nread, ms.HeapSys)
}'''
b='''	fmt.Printf("F25CHECK\\treads=%d\\texact=%d\\tverify_deep=ok\\theap_sys=%d\\n", nread, nread, ms.HeapSys)
	var none int
	pr, err := pruneHistoryStore(dir,historyPruneOptions{Bucket:"b",KeepLast:&none},true)
	mustOK(t,err)
	if pr.VersionsPruned != nread-len(hist) {t.Fatalf("actual pruned %d expected %d",pr.VersionsPruned,nread-len(hist))}
	rp,err:=repackStore(dir,repackOptions{Tier:"cold",TargetBytes:defaultPackTargetBytes,MaxLivePercent:99,Compress:true})
	mustOK(t,err)
	s,err=OpenStore(dir);mustOK(t,err);defer s.Close()
	live := map[string][][]byte{}
	survivors:=map[[32]byte][]byte{}
	for key,vs:=range hist{
		w:=vs[len(vs)-1]
		_,b,err:=s.GetObject("b",key);mustOK(t,err)
		if !bytes.Equal(w,b){t.Fatalf("survivor after native prune differs %s",key)}
		old,_,err:=s.ListVersions("b",key);mustOK(t,err)
		if len(old)!=0{t.Fatalf("history remains %s",key)}
		live[key]=[][]byte{w}
		survivors[sha256.Sum256(w)]=w
	}
	pruneProof,err:=s.Verify(true);mustOK(t,err)
	if !pruneProof.OK(){t.Fatalf("post-prune proof: %+v",pruneProof)}
	t.Setenv("F25_DUMP","")
	fmt.Printf("LR332POST\\tpruned=%d\\tkeys=%d\\tpackWrites=%d exact=true\\n",pr.VersionsPruned,len(live),rp.PacksWritten)
	f25Dissect(t,s,dir,live,survivors)
}'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b).replace('func TestF25Lab(', 'func TestLR332NativePrune('))
