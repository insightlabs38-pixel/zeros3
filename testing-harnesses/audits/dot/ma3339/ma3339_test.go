package main
import (
    "bytes"
    "os"
    "path/filepath"
    "reflect"
    "testing"
)
func TestMA3339CandidateAndMemo(t *testing.T){
    useProductionLayout(t)
    df56Writer(t,true)
    dir,_,_,s:=df56Populate(t,306)
    defer s.Close()
    names,e:=os.ReadDir(filepath.Join(dir,segDirName))
    mustOK(t,e)
    checked:=0
    for _,f:=range names{
        if _,_,ok:=parseSegName(f.Name());!ok||f.IsDir(){continue}
        p:=filepath.Join(dir,segDirName,f.Name())
        var cached segScanMemo
        plain,e:=cached.scan(p)
        mustOK(t,e)
        if plain.sealed||plain.badHdr{continue}
        if plain.unitsChecked{t.Fatal("ordinary scan collected transaction candidates")}
        remembered,e:=cached.get(p,true,true)
        mustOK(t,e)
        if remembered.unitsChecked{t.Fatal("ordinary memo should fall back, not rehash to obtain hints")}
        direct,e:=scanSegmentFilePrefilter(p,true)
        mustOK(t,e)
        if !direct.unitsChecked || !reflect.DeepEqual(plain.entries,direct.entries) || plain.valid!=direct.valid {
            t.Fatalf("candidate scan changed valid prefix")
        }
        want,e:=readTxnUnits(p,plain.entries,s.txnKey,s.txnTag)
        mustOK(t,e)
        for _,sc:=range []segScan{remembered,direct}{
            got,e:=readSegmentTxnUnits(p,sc,s.txnKey,s.txnTag)
            mustOK(t,e)
            if len(got)!=len(want){t.Fatal("authenticated units differ",len(got),len(want))}
            for i,u:=range got{
                w:=want[i]
                if u.off!=w.off||u.n!=w.n||u.first!=w.first||!bytes.Equal(u.frames,w.frames)||!bytes.Equal(u.tail,w.tail){t.Fatal(i)}
            }
        }
        checked+=len(want)
    }
    if checked==0{t.Fatal("fixture lacks publication units")}
    t.Logf("MA3339 exact %d native units through checked index and older memo fallback",checked)
}
