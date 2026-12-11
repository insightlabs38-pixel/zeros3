from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a='type packCompressor struct {'
assert s.count(a)==1
s=s.replace(a,'var lr470ClusterMetadata atomic.Bool\n\n'+a+'\n lr470Manifest func([32]byte)bool')
i=s.index('func (s *Store) carryLivePacksOnce(')
a='comp := newBlockCompressor(enc.Compress, enc.BlockLog)'
j=s.index(a,i)+len(a)
s=s[:j]+'''
 if comp!=nil&&lr470ClusterMetadata.Load(){comp.lr470Manifest=live.hasManifest}
'''+s[j:]
i=s.index('func (s *Store) stagePackWithin(')
a='if workers := maintWorkers(); workers > 1 && len(batch) >= 2*stageWindowRecords {'
j=s.index(a,i)
s=s[:j]+'''if comp!=nil && comp.lr470Manifest!=nil && t==tierHot && len(batch)>=128 {
        group:=make([]compactCandidate,0,len(batch))
        for _,c:=range batch{if comp.lr470Manifest(c.sum){group=append(group,c)}}
        for _,c:=range batch{if !comp.lr470Manifest(c.sum){group=append(group,c)}}
        batch=group
    }
    '''+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr469/src/lr469_pack_locality_linux_test.go').read_text().replace('LR469','LR470').replace('lr469','lr470')
a='for _, phase := range []string{"raw", "repack"} {'
assert t.count(a)==1
t=t.replace(a,'''defer lr470ClusterMetadata.Store(false)
            type fingerprint struct { codec byte; stored,logical uint32 }
            previous:=map[[32]byte]fingerprint{}
            var prevSize int64
            for _,phase:=range []string{"ordinary","clustered"}{
              dir:=t.TempDir()
              copyTreeT(t,root,dir)
              lr470ClusterMetadata.Store(phase=="clustered")''')
t=t.replace('if phase == "repack" {','{').replace('repackStore(root,','repackStore(dir,')
a='st, e := OpenStore(root)'
assert t.count(a)==1
t=t.replace(a,'st, e := OpenStore(dir)')
a='''			for _, q := range []struct {'''
assert t.count(a)==1
t=t.replace(a,'''            if phase=="ordinary"{prevSize=size}else if prevSize!=size{t.Fatal("record layout changed aggregate pack size",prevSize,size)}
             for _,p:=range ps.packs{
               _, entries,e:=loadPackFile(p.path);mustOK(t,e)
               for _,e:=range entries {
                 fp:=fingerprint{e.codec,e.stored,e.logical}
                 if phase=="ordinary"{previous[e.sha]=fp}else{
                   if got,ok:=previous[e.sha];!ok||got!=fp{t.Fatal("record changed codec or size",e.sha,got,fp)}
                 }
               }
             }
'''+a)
(p/'src/lr470_pack_locality_linux_test.go').write_text(t)
