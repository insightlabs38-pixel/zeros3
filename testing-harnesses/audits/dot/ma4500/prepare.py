from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4490CrossFormatActualRetention','TestMA4500IndependentPhysicalRepack').replace('MA4490 fs=', 'MA4500 fs=')
old='pruned := storeSize4450(t, dir)'
assert s.count(old)==1
s=s.replace(old,old+'''
            original := dir
            for _,cut:=range []int{50,95,100}{
                v,e:=os.MkdirTemp(os.Getenv("MA4490_PHYS_ROOT"),"repack-copy-");ok4450(t,e)
                func(){
                    defer os.RemoveAll(v)
                    ok4450(t,os.CopyFS(v,os.DirFS(original)))
                    before:=storeSize4450(t,v)
                    res,e:=repackStore(v,repackOptions{TargetBytes:8<<20,MaxLivePercent:cut,Compress:true});ok4450(t,e)
                    if !res.LiveSetOK{t.Fatal("repack live set",res.Issues)}
                    after:=storeSize4450(t,v)
                    dir=v
                    start()
                    read(f.Current)
                    proof,e:=s.Verify(true);ok4450(t,e)
                    if !proof.OK(){t.Fatal("deep repack verify",cut,proof.Issues)}
                    end()
                    dir=original
                    t.Logf("MA4500 shape=%s layout=%s cut=%d copied_store_alloc=%d final_alloc=%d selection=%d rewrites=%d bytes_read=%d bytes_written=%d",f.Shape,f.Layout,cut,before.allocated,after.allocated,res.PacksSelected,res.PacksRewritten,res.BytesRead,res.BytesWritten)
                }()
            }
''')
b.write_text(s)
