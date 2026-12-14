from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text();r=b.read_text()
r=r[r.index("func TestMA3192PagedReproof"):]
i=r.index("var keys []string")
j=r.index("\n\tid := ma3175WideSnapshot",i)
r=r[:i]+"keys:=names[:4096]"+r[j:]
a='''	if first == nil || first.proof == nil || len(first.proof.pages) < 20 {
		t.Fatal("proof did not exercise a real tree")
	}'''
b='''	if first == nil || first.proof == nil || len(first.proof.pages) < 20 || len(first.keyOffsets)==0 {
		t.Fatal("proof did not exercise a real compact paged tree")
	}
    var private *snapshotMemo
    d,unused,info,e:=srv.store.readSnapshotFrameStatProof(id,false,&private)
    mustOK(t,e)
    if info==nil||len(unused)!=0||private==nil||len(d.Entries)!=len(keys)||private.frame!=first.proof.frame||!slices.Equal(private.pages,first.proof.pages){
       t.Fatal("combined open retains portable bytes or lost fresh proof")
    }
    stored,e:=os.ReadFile(srv.store.snapshotPath(id));mustOK(t,e)
    if private.frame!=sha256.Sum256(stored){t.Fatal("shared frame is not exact")}
    t.Log("MA3203 exact compact index proof without portable frame copy")'''
assert r.count(a)==1;r=r.replace(a,b)
a='&x.keys[0] != &first.keys[0]'
b='len(x.keyOffsets)==0 || &x.keyOffsets[0] != &first.keyOffsets[0] || &x.mans[0] != &first.mans[0]'
assert r.count(a)==1;r=r.replace(a,b)
s=s.replace('\n\t"time"','\n\t"time"\n\t"sync"\n\t"net/http"')
c.write_text(s+"\n"+r)
