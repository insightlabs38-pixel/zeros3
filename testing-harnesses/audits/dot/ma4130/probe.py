from pathlib import Path
import sys

src,out=map(Path,sys.argv[1:])
s=src.read_text().replace("4104","4130")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put('[]string{"smol","pythia","olmo"}','[]string{"pythia"}')
put('[]string{"cdc","mixed","archive","mixed-joint","mixed-no-rep","mixed-no-delta"}',
    '[]string{"cdc","mixed","archive","mixed-no-rep"}')
put('ma4130Layout(t,d,"before")',
    '''ma4130Layout(t,d,"before")
                    originals:=ma4130AuditPacks(t,l,key,mode,"before",nil)''')
put('l.reclaim()\n\t\t\t\t\tl.close()',
    '''ma4130AuditPacks(t,l,key,mode,"applied",originals)
                    l.reclaim()
                    l.close()''')
put('ma4130Layout(t,d,"after")',
    '''ma4130Layout(t,d,"after")
                    ma4130AuditPacks(t,l,key,mode,"reclaimed",originals)''')
s+='''
func ma4130AuditPacks(t *testing.T,l *authLab,key,mode,phase string,original map[[32]byte]bool) map[[32]byte]bool{
    t.Helper()
    s:=l.s
    rr,e:=s.computeReachability(false)
    mustOK(t,e)
    if !rr.OK()||!rr.deletionSafe(){t.Fatalf("unexpected reachability warnings %v",rr.Issues)}
    live:=rr.liveSet()
    old,cur,e:=s.ListVersions("b",key)
    mustOK(t,e)
    if cur==nil||len(old)!=2{t.Fatal("version witness not intact")}
    manifests:=make([]manifestV1,0,3)
    for _,v:=range old{
        m,e:=s.readVerifiedManifest(v.manifestUUID,v.manifestSHA256)
        mustOK(t,e)
        manifests=append(manifests,m)
    }
    _,m,e:=s.HeadObject("b",key)
    mustOK(t,e)
    manifests=append(manifests,m)
    own:=map[[32]byte]uint8{}
    for _,m:=range manifests{
        sum,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
        rec,e:=s.authLoad(sum);mustOK(t,e)
        bit:=uint8(1)
        if rec!=nil&&rec.Root!=nil{
            bit=2
            cl,e:=s.repClosureOf(rec.Root);mustOK(t,e)
            if len(cl.bodies)!=0{t.Fatal("fixture expected an independent model root")}
            for _,ref:=range cl.chunks{
                d,e:=decodeHexSHA256(ref.SHA256);mustOK(t,e)
                own[d]|=4
            }
        }
        for _,ref:=range m.Chunks {
            d,e:=decodeHexSHA256(ref.SHA256);mustOK(t,e)
            own[d]|=bit
        }
    }
    direct:=map[string][2]int64{}
    for sum,bits:=range own{
        mark:="dead"
        if live.has(sum){mark="live"}
        k:=fmt.Sprintf("bits%d-%s",bits,mark)
        a:=direct[k];a[0]++;direct[k]=a
    }
    seen:=map[[32]byte]bool{}
    counts:=map[string][2]int64{}
    err:=filepath.WalkDir(l.dir,func(path string,d fs.DirEntry,err error)error{
        if err!=nil{return err}
        if d.IsDir()||!strings.HasSuffix(path,packFileSuffix){return nil}
        fi,err:=d.Info();if err!=nil{return err}
        f,err:=os.Open(path);if err!=nil{return err}
        es,_,err:=readPackLayout(f,fi.Size())
        closeErr:=f.Close()
        if err!=nil{return err};if closeErr!=nil{return closeErr}
        for _,ent:=range es{
            seen[ent.sha]=true
            age:="new"
            if original==nil||original[ent.sha]{age="incumbent"}
            mark:="dead"
            if live.has(ent.sha){mark="live"}
            if live.hasManifest(ent.sha){mark="manifest"}
            key:=fmt.Sprintf("%s-%s-bits%d-codec%d",age,mark,own[ent.sha],ent.codec)
            a:=counts[key]
            a[0]++
            a[1]+=int64(ent.stored)+ent.recHdr()+packIndexEntrySize
            counts[key]=a
        }
        return nil
    })
    mustOK(t,err)
    if len(seen)==0{t.Fatal("no physical pack records")}
    for sum,bits:= range own{
        if phase=="reclaimed"&&bits&5!=0&&!live.has(sum){
            t.Fatalf("live representation/direct dependency absent: %x bits=%d",sum[:6],bits)
        }
        mark:="dead"
        if live.has(sum){mark="live"}
        k:=fmt.Sprintf("bits%d-%s",bits,mark)
        if seen[sum]{a:=direct[k];a[1]++;direct[k]=a}
    }
    raw,e:=json.Marshal(counts);mustOK(t,e)
    provenance,e:=json.Marshal(direct);mustOK(t,e)
    t.Logf("MA4130 pack accounting mode=%s phase=%s roots=%d/%d/%d/%d records=%s source_digest_present=%s",
        mode,phase,rr.CurrentRootCount,rr.HistoricalRootCount,rr.MultipartRootCount,rr.SnapshotRootCount,raw,provenance)
    return seen
}
'''
put('"encoding/json"','"encoding/json"\n "fmt"')
out.write_text(s)
