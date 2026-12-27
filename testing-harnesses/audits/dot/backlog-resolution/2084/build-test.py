from pathlib import Path
p=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/2081/regression_test.go').read_text()
s=s.replace('"crypto/sha256"','').replace('"encoding/binary"','').replace('"fmt"','"fmt"\n"errors"')
start=s.index('type fanSink2081 struct')
cpu=s.index('func cpu2081()',start)
endcpu=s.index('func fanRootBundles2081',cpu)
end=s.index('func TestBacklogActualMultiBaseNativeFan2081',endcpu)
s=s[:start]+s[cpu:endcpu]+s[end:]
s=s.replace('TestBacklogActualMultiBaseNativeFan2081','TestBacklogNativeMultiBaseBundles2084')
a=s.index('render := func(shared bool)')
b=s.index('for i, b := range bases {\n\t\t\t\tvar seed',a)
old=s[a:b]
new='''render:=func(shared bool)[][]byte{
              out:=make([][]byte,len(bases))
              if shared{
                bs:=make([]bytes.Buffer,len(bases));targets:=make([]FileTreeBundleTarget,len(bs))
                for i,b:=range bases{targets[i]=FileTreeBundleTarget{Base:b.Gen,Writer:&bs[i]}}
                results,e:=s.FileTreeBundleExportMany(id,target.Gen,targets,2);must(e)
                if len(results)!=len(bases){t.Fatal("actual native recipients")}
                for i:=range bs{out[i]=bs[i].Bytes();if results[i].Root.Commitment()!=target.Commitment()||results[i].BaseGeneration!=bases[i].Gen||results[i].BundleBytes!=int64(len(out[i])){t.Fatal("exact native result")}}
              }else{
                for i,b:=range bases{var o bytes.Buffer;_,e:=s.FileTreeBundleExport(id,target.Gen,b.Gen,&o,2);must(e);out[i]=o.Bytes()}
              }
              for i,b:=range out{if !bytes.Equal(b,oracle[i]){t.Fatal("ordinary native bundle differs",i)}}
              return out
            }
            shared:=render(true)
            plans:=make([]rootBundleFanTarget,len(bases))
            for i,b:=range bases{p,e:=s.ftNeeds(target,b);must(e);plans[i]=rootBundleFanTarget{plan:p}}
            union,e:=rootFanUnion(plans);must(e)
            t.Logf("actual native %s bases=%d separate-chunks=%d union-chunks=%d",q.name,len(bases),encoded,len(union))
            // Full and incremental outputs together remain ordinary bundles.
            var stockFull,gotFull,gotFirst bytes.Buffer
            _,e=s.FileTreeBundleExport(id,target.Gen,0,&stockFull,2);must(e)
            rr,e:=s.FileTreeBundleExportMany(id,target.Gen,[]FileTreeBundleTarget{{Base:0,Writer:&gotFull},{Base:bases[0].Gen,Writer:&gotFirst}},2);must(e)
            if len(rr)!=2||rr[0].BaseGeneration!=0||!bytes.Equal(stockFull.Bytes(),gotFull.Bytes())||!bytes.Equal(oracle[0],gotFirst.Bytes()){t.Fatal("full mixed exact")}
            if q.name=="delta"{
               // 64 real recipients can hold repeated earlier root states.
               buffers:=make([]bytes.Buffer,64);targets:=make([]FileTreeBundleTarget,64)
               for i:=range targets{targets[i]=FileTreeBundleTarget{Base:bases[i%len(bases)].Gen,Writer:&buffers[i]}}
               rr,e:=s.FileTreeBundleExportMany(id,target.Gen,targets,2);must(e)
               if len(rr)!=64{t.Fatal("64 actual recipients")}
               for i,b:=range buffers{if !bytes.Equal(b.Bytes(),oracle[i%len(bases)]){t.Fatal("repeated base output differs")}}
               // API fails on supplied invalid outputs and never silently writes short records.
               var sentinel bytes.Buffer
               if _,e=s.FileTreeBundleExportMany(id,target.Gen,[]FileTreeBundleTarget{{Base:bases[0].Gen,Writer:&sentinel},{Base:bases[1].Gen,Writer:nil}},2);e==nil||sentinel.Len()!=0{t.Fatal("nil writer preflight")}
               if _,e=s.FileTreeBundleExportMany(id,target.Gen,[]FileTreeBundleTarget{{Base:target.Gen,Writer:&sentinel}},2);e==nil||sentinel.Len()!=0{t.Fatal("invalid base preflight")}
               if _,e=s.FileTreeBundleExportMany(id,target.Gen,[]FileTreeBundleTarget{{Base:bases[0].Gen,Writer:shortBundle2084{}}},2);!errors.Is(e,io.ErrShortWrite){t.Fatal("short writer",e)}
               if _,e=s.FileTreeBundleExportMany(id,target.Gen,[]FileTreeBundleTarget{{Base:bases[0].Gen,Writer:&failBundle2084{}}},2);!errors.Is(e,io.ErrUnexpectedEOF){t.Fatal("failing writer",e)}
               // Actual offline tree command staged output directory.
               parent:=t.TempDir();dest:=filepath.Join(parent,"many")
               generations:=[]uint64{0};for _,b:=range bases{generations=append(generations,b.Gen)}
               var shown bytes.Buffer
               must(s.treeCommand("bundle-export-many",[]string{id},treeArgs{gen:target.Gen,bases:generations,out:dest},bytes.NewReader(nil),&shown))
               got,e:=os.ReadFile(filepath.Join(dest,"full.zs3t"));must(e);if !bytes.Equal(got,stockFull.Bytes()){t.Fatal("actual command full")}
               for i,b:=range bases{got,e:=os.ReadFile(filepath.Join(dest,fmt.Sprintf("base-%020d.zs3t",b.Gen)));must(e);if !bytes.Equal(got,oracle[i]){t.Fatal("actual command recipient")}}
               bad:=filepath.Join(parent,"invalid")
               if _,e=s.exportTreeBundlesMany(id,target.Gen,[]uint64{target.Gen},bad);e==nil{t.Fatal("invalid CLI base")}
               if _,e=os.Lstat(bad);!os.IsNotExist(e){t.Fatal("partial output directory")}
               if _,e=s.exportTreeBundlesMany(id,target.Gen,[]uint64{bases[0].Gen,bases[0].Gen},bad);e==nil{t.Fatal("duplicate CLI base")}
               if _,e=s.exportTreeBundlesMany(id,target.Gen,[]uint64{bases[0].Gen},dest);!errors.Is(e,fs.ErrExist){t.Fatal("existing output",e)}
               staged,e:=filepath.Glob(filepath.Join(parent,".zs3t-many-*"));must(e);if len(staged)!=0{t.Fatal("leaked staging directories")}
            }
            '''
s=s[:a]+new+s[b:]
s=s.replace('out, _ := render(shared)','out := render(shared)')
s+='''\ntype shortBundle2084 struct{}
func(shortBundle2084)Write(p []byte)(int,error){return len(p)-1,nil}
type failBundle2084 struct{calls int}
func(w *failBundle2084)Write(p []byte)(int,error){w.calls++;if w.calls>1{return 0,io.ErrUnexpectedEOF};return len(p),nil}
'''
(p/'regression_test.go').write_text(s)
