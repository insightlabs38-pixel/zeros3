package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "io/fs"
 "os"
 "path/filepath"
 "slices"
 "syscall"
 "testing"
)

func ma4076Footprint(t *testing.T, dir string) (regular, blocks, files int64) {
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

func TestMA4076RealHistory(t *testing.T) {
	tmp := os.Getenv("ZEROS3_AUDIT_EXT4_TMP")
	dir := os.Getenv("ZEROS3_LR970_DIR")
	if tmp==""||dir==""{t.Fatal("missing explicit fixture and storage roots")}
	raw,e:=os.ReadFile(filepath.Join(dir,"manifest.json"))
	mustOK(t,e)
	type row struct{File,Family,Role,Dtype,Sha256 string;Count,Step int}
	var manifest []row
	mustOK(t,json.Unmarshal(raw,&manifest))
	if len(manifest)!=27{t.Fatalf("fixture count %d",len(manifest))}
	for _,family:=range []string{"smol","pythia","olmo"}{
		t.Run(family,func(t *testing.T){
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
			const key="evidence/trajectory.safetensors"
			for _,mode:=range []string{"cdc","stock-no-zn7","stock"}{
				t.Run(mode,func(t *testing.T){
					d,e:=os.MkdirTemp(tmp,"store-")
					mustOK(t,e)
					t.Cleanup(func(){if e:=os.RemoveAll(d);e!=nil{t.Error(e)}})
					l:=&authLab{t:t,dir:d,want:map[string][]byte{}}
					l.open()
					t.Cleanup(l.close)
					mustOK(t,l.s.CreateBucket("b"))
					var mount syscall.Statfs_t
					mustOK(t,syscall.Statfs(d,&mount))
					if mount.Type!=0xef53{t.Fatalf("store mount type %#x",mount.Type)}
					a0,b0,c0:=ma4076Footprint(t,d)
					for _,v:=range versions{l.put(key,v)}
					l.reclaim()
					var rep OptimizeReport
					if mode!="cdc"{
						p:=df110ZN7Policy(mode=="stock-no-zn7")
						p.noPlanCache=true
						rep,e=l.s.AuthorityOptimize(context.Background(),p)
						mustOK(t,e)
						if rep.Failed!=0||rep.Nodes!=len(versions){t.Fatalf("unexpected applied plan %+v",rep)}
					}
					l.reclaim()
					l.close()
					l.open()
					l.s.SetAuthorityCache(0)
					l.verifyOK("fresh reopened training holdout")
					a,b,c:=ma4076Footprint(t,d)
					old,cur,e:=l.s.ListVersions("b",key)
					mustOK(t,e)
					if len(old)!=len(versions)-1||cur==nil{t.Fatal("incomplete version history")}
					ofs:=[]int{headerLen-3,headerLen,headerLen+32767,headerLen+(256<<10)-3,headerLen+(512<<10)-1}
					for i,v:=range versions{
						var m manifestV1
						if i==len(old){_,m,e=l.s.HeadObject("b",key)}else{m,e=l.s.readVerifiedManifest(old[i].manifestUUID,old[i].manifestSHA256)}
						mustOK(t,e)
						if m.ObjectSHA256!=ma4076DigestHex(v){t.Fatalf("wrong selected version %d",i)}
						for _,o:=range append([]int{-1},ofs...){
							lo,hi:=o,o+4095
							if o<0{lo,hi=0,len(v)-1}
							out,e:=df110Read(l.s,m,int64(lo),int64(hi))
							mustOK(t,e)
							if !bytes.Equal(out,v[lo:hi+1]){t.Fatalf("object %d range %d..%d changed",i,lo,hi)}
						}
					}
					last:=versions[len(versions)-1]
					signed:=gf2SignedReader(t,l)
					if !bytes.Equal(signed(key,0,0),last){t.Fatal("signed whole response changed")}
					for _,o:=range ofs{
						if !bytes.Equal(signed(key,o,4096),last[o:o+4096]){t.Fatal("signed range changed")}
					}
					opts:=0
					if rep.ZN7!=nil{opts=rep.ZN7.Options}
					containers:=zn7Containers(t,l.s)
					if mode!="stock"&&(opts!=0||containers!=0){t.Fatal("negative control had ZN7")}
					t.Logf("MA4076 family=%s mode=%s nodes=%d options=%d applied=%d zn7_options=%d zn7_containers=%d logical=%d alloc=%d files=%d",family,mode,rep.Nodes,rep.Options,rep.Applied,opts,containers,a-a0,b-b0,c-c0)
				})
			}
			t.Logf("MA4076 exact: %s: all three signed current and direct archived controls",family)
		})
	}
}

func ma4076DigestHex(data []byte) string{
	sum:=sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
