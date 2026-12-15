package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"fmt";"io/fs";"os";"path/filepath";"slices";"syscall";"testing")
var ma4090OneHop bool
func ma4090Footprint(t *testing.T, dir string) (regular, blocks, files int64) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == filepath.Join(dir, "tmp") {
			return filepath.SkipDir
		}
		if e.IsDir() {
			return nil
		}
		st, err := e.Info()
		if err != nil {
			return err
		}
		if st.Mode().IsRegular() {
			regular += st.Size()
			blocks += int64(st.Sys().(*syscall.Stat_t).Blocks) * 512
			files++
		}
		return nil
	})
	mustOK(t, err)
	return
}


func ma4090Fixture(t *testing.T,dir,family string) [][]byte{
raw,e:=os.ReadFile(filepath.Join(dir,"manifest.json"))
	mustOK(t,e)
	type row struct{File,Family,Role,Dtype,Sha256 string;Count,Step int}
	var manifest []row
	mustOK(t,json.Unmarshal(raw,&manifest))
	if len(manifest)!=27{t.Fatalf("fixture count %d",len(manifest))}

			var steps []int
			for _,r:=range manifest{
				if r.Family==family&&!slices.Contains(steps,r.Step){steps=append(steps,r.Step)}
			}
			slices.Sort(steps)
			if len(steps)!=3{t.Fatal(steps)}
			versions:=make([][]byte,0,len(steps))
			headerLen:=0
			for _,step:=range steps{
				var data []byte
				mp:=map[string]any{}
				for _,r:=range manifest{
					if r.Family!=family||r.Step!=step{continue}
					b,e:=os.ReadFile(filepath.Join(dir,"data",r.File))
					mustOK(t,e)
					sum:=sha256.Sum256(b)
					if len(b)!=r.Count||len(b)!=256<<10||hex.EncodeToString(sum[:])!=r.Sha256{t.Fatal("sample differs",r.File)}
					w:=2
					if r.Dtype=="F32"{w=4}else if r.Dtype!="BF16"&&r.Dtype!="F16"{t.Fatal(r.Dtype)}
					mp[r.Role]=map[string]any{"dtype":r.Dtype,"shape":[]int{len(b)/w},"data_offsets":[]int{len(data),len(data)+len(b)}}
					data=append(data,b...)
				}
				if len(mp)!=3{t.Fatal("incomplete checkpoint")}
				h,e:=json.Marshal(mp)
				mustOK(t,e)
				if headerLen!=0&&headerLen!=len(h)+8{t.Fatal("header moved")}
				headerLen=len(h)+8
				frame:=make([]byte,0,headerLen+len(data))
				frame=binary.LittleEndian.AppendUint64(frame,uint64(len(h)))
				frame=append(frame,h...)
				versions=append(versions,append(frame,data...))
			}
return versions
}

func ma4090Depth(t *testing.T,l *repLab,key string) (n,maximum int){
	entry,_:=l.manifest(key)
	root,e:=l.s.loadRepRoot(entry.manifestUUID)
    if os.IsNotExist(e){return}
	mustOK(t,e)
	if root==nil{return}
	src:=l.s.newRepSource(root.Descs,nil)
	defer src.close()
	env:=&repEnv{Src:src,Limits:repProdLimits}
	call,e:=env.open(root.Rep)
	mustOK(t,e)
	if call.Rep.Kind!=repKindModel{return}
	for i,m:=range call.Rep.Members{
		if m.Role!=repDerived{continue}
		c,e:=call.child(i)
		mustOK(t,e)
		h,e:=repModelHops(c)
		mustOK(t,e)
		n++
		maximum=max(maximum,h)
	}
	return
}

func TestMA4090ReferenceRetirement(t *testing.T){
	defer func(){ma4090OneHop=false}()
	tmp:=os.Getenv("ZEROS3_AUDIT_EXT4_TMP")
	dir:=os.Getenv("ZEROS3_LR970_DIR")
	if tmp==""||dir==""{t.Fatal("missing explicit fixture roots")}
	for _,family:=range []string{"olmo","pythia","smol","synthetic-admission-control"}{
		t.Run(family,func(t *testing.T){
			var versions [][]byte
			if family=="synthetic-admission-control"{
				data:=bytes.Repeat([]byte{0,60,1,60},1<<16)
				for i:=range 3{
					data[111+9*i]^=byte(3+i)
					versions=append(versions,bytes.Clone(repZ4ModelSafetensors(t,data)))
				}
			}else{versions=ma4090Fixture(t,dir,family)}
			for _,shallow:=range []bool{false,true}{
				t.Run(fmt.Sprint(shallow),func(t *testing.T){
					ma4090OneHop=shallow
					p,e:=os.MkdirTemp(tmp,"store-")
					mustOK(t,e)
					t.Cleanup(func(){if e:=os.RemoveAll(p);e!=nil{t.Error(e)}})
					l:=&repLab{t:t,dir:p,mode:repModePrefer,want:map[string][]byte{}}
					l.open()
					t.Cleanup(l.close)
					mustOK(t,l.s.CreateBucket("b"))
					var mount syscall.Statfs_t
					mustOK(t,syscall.Statfs(p,&mount))
					if mount.Type!=0xef53{t.Fatalf("unexpected mount %#x",mount.Type)}
					_,initial,_:=ma4090Footprint(t,p)
					for i,v:=range versions{
						l.put(fmt.Sprintf("stage-%d.safetensors",i),v)
					}
					l.exact("all exact before retiring predecessors")
					const head="stage-2.safetensors"
					tensors,depth:=ma4090Depth(t,l,head)
					if shallow&&depth>2{t.Fatalf("one reference hop exceeded: %d",depth)}
					if family=="synthetic-admission-control"&&tensors==0{t.Fatal("control did not exercise model kind")}
					l.close()
					_,before,_:=ma4090Footprint(t,p)
					l.open()
					for i:=range 2{
						key:=fmt.Sprintf("stage-%d.safetensors",i)
						mustOK(t,l.s.DeleteObject("b",key))
						delete(l.want,key)
					}
					l.offline(func(){
						for i:=range 2{
							zero:=0
							key:=fmt.Sprintf("stage-%d.safetensors",i)
							_,e:=pruneHistoryStore(p,historyPruneOptions{Bucket:"b",Key:key,KeepLast:&zero},true)
							mustOK(t,e)
						}
						_,e:=gcCollect(p,true);mustOK(t,e)
						_,e=repackStore(p,repackOptions{TargetBytes:1<<20,MaxLivePercent:100,Compress:true});mustOK(t,e)
					})
					l.s.SetAuthorityCache(0)
					l.exact("only head remains after actual GC and repack")
					finalTensors,finalDepth:=ma4090Depth(t,l,head)
					if finalDepth!=depth||finalTensors!=tensors{t.Fatal("remaining model lineage changed under maintenance")}
					_,after,_:=ma4090Footprint(t,p)
					v:=versions[len(versions)-1]
					queries:=[]int{0,4093,len(v)/3,len(v)/2,len(v)-4096}
					var stored int64
					func(){
						repSourceObserver=func(st repReadStats,_ repCodecTrace){stored+=st.StoredBytes}
						defer func(){repSourceObserver=nil}()
						for _,off:=range queries{
							_,_,got,e:=l.s.GetObjectRange("b",head,byteRange{int64(off),int64(off+4095)})
							mustOK(t,e)
							if !bytes.Equal(got,v[off:off+4096]){t.Fatal("incorrect current data")}
						}
					}()
					// Use exactly the same already-open store for stock signed HTTP handling.
					signed:=gf2SignedReader(t,&authLab{t:t,dir:p,s:l.s})
					if !bytes.Equal(signed(head,0,0),v){t.Fatal("incorrect signed whole")}
					for _,off:=range queries{
						if !bytes.Equal(signed(head,off,4096),v[off:off+4096]){t.Fatal("incorrect signed range")}
					}
					t.Logf("MA4090 family=%s shallower=%t tensors=%d depth=%d initial=%d all=%d retained=%d source_bytes=%d",family,shallow,tensors,depth,initial,before-initial,after-initial,stored)
				})
			}
			t.Logf("MA4090 exact: %s signed head and verified retained model",family)
		})
	}
}
