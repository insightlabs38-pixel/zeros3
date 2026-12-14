from pathlib import Path
import sys
a,b,c,d=map(Path,sys.argv[1:])
s=a.read_text().replace('"net/url"','"net/url"\n"os"').replace("df22Store(t, 5, 1_200_000)","lr898Store(t)")
s=s.replace('t.Fatal("no offloaded packs")','t.Fatalf("no offloaded packs: %+v",rep)')
s=s.replace('f := ma3275Fixture(t, s, data)','f := ma3275Fixture(t, s, data)\n t.Logf("LR898 physical codec=%d record=%d",f.codec,f.physical)')
s=s.replace("TestMA3284NaturalSignedRangeReplay", "TestLR898CompressibleSignedRangeReplay").replace('[]string{"cohort", "two-spans", "serial", "spread"}','[]string{"cohort", "serial"}').replace("MA3284 exact scenario=","LR898 exact scenario=")
c.write_text(s+'''
func lr898Store(t *testing.T)(string,map[string][]byte){
    old:=smallObjectSegments
    smallObjectSegments=false // DF23: keep live manifests out of offloadable chunk packs
    t.Cleanup(func(){smallObjectSegments=old})
    dir:=t.TempDir()
    raw,e:=os.ReadFile(os.Getenv("LR898_INPUT"))
    mustOK(t,e)
    if len(raw)!=4<<20 {t.Fatal("wrong fixture length")}
    s,e:=OpenStore(dir);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","curl-tar-prefix",raw,"application/octet-stream",nil)
    mustOK(t,e)
    mustOK(t,s.Close())
    b5Repack(t,dir,repackOptions{BlockLog:14})
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true})
    mustOK(t,e)
    return dir,map[string][]byte{"curl-tar-prefix":raw}
}
''')
f=b.read_text()
k="type ma3275Target struct {"
assert f.count(k)==1
f=f.replace(k,k+"\n codec uint8\n physical uint32",1)
loc_test="if !ok || m.length(i) < 32<<10 {"
assert f.count(loc_test)==1
f=f.replace(loc_test,"if !ok || !isBlockedCodec(loc.codec) || m.length(i) < 32<<10 {")
point="return ma3275Target{k, b, m.start(i) + 8192, at, end}"
assert f.count(point)==1
f=f.replace(point,"return ma3275Target{uint8(loc.codec),loc.stored,k,b,m.start(i)+8192,at,end}")
d.write_text(f)
