package main
import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
 "io"
 "strings"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)
func TestBacklogRef64(t *testing.T) {
	root:=os.Getenv("ZEROS3_REF64_DATA"); if root==""&&os.Getenv("ZEROS3_REF65_STRUCTURED")==""{t.Fatal("supply local panel")}
	source:=os.Getenv("ZEROS3_REF64_SOURCE")
	type panel struct{name string; recs [][]byte}
	var all []panel
	for _,d:=range []string{"data","hold-data"}{if root==""{break}
		files,_:=filepath.Glob(filepath.Join(root,d,"*.log"));slices.Sort(files)
		for _,p:=range files{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};var recs [][]byte
			for off:=0;off<len(b);off+=8<<10{recs=append(recs,b[off:min(off+8<<10,len(b))])}
			all=append(all,panel{filepath.Base(p),recs})
		}
	}
	if source!="" {
		files,_:=filepath.Glob(filepath.Join(source,"zeros3_df*test.go"));slices.Sort(files)
		for group:=0;group<3;group++ {
			var recs [][]byte
			for i:=group;i<len(files)&&len(recs)<160;i+=3{b,e:=os.ReadFile(files[i]);if e!=nil{t.Fatal(e)};for off:=0;off<len(b)&&len(recs)<160;off+=16<<10 {recs=append(recs,b[off:min(off+16<<10,len(b))])}}
			all=append(all,panel{fmt.Sprintf("native-source-%d",group),recs})
		}
	}
	if wheels:=os.Getenv("ZEROS3_REF64_WHEELS"); wheels!=""{
		for _,sub:=range []string{"corpus","holdout","confirmation-wheels","extra-multidict","extra-xxhash"}{
			var paths []string
			e:=filepath.WalkDir(filepath.Join(wheels,sub),func(path string,d os.DirEntry,e error)error{
				if e!=nil{return e};if !d.IsDir()&&strings.HasSuffix(path,".whl"){paths=append(paths,path)};return nil})
			if e!=nil{t.Fatal(e)};slices.Sort(paths)
			var recs [][]byte
			for _,path:=range paths {
				b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
				ch:=newCDCChunker(bytes.NewReader(b));for {v,e:=ch.nextView();if e==io.EOF{break};if e!=nil{t.Fatal(e)};recs=append(recs,bytes.Clone(v))}
				ch.release()
			}
			all=append(all,panel{"wheels-"+sub,recs})
		}
	}
	if structured:=os.Getenv("ZEROS3_REF65_STRUCTURED"); structured!=""{
		dirs,e:=os.ReadDir(structured);if e!=nil{t.Fatal(e)}
		for _,d:=range dirs{if !d.IsDir(){continue};if _,e=os.Stat(filepath.Join(structured,d.Name()+".manifest.tsv"));e!=nil{continue} // only complete fetches
			var paths []string;var recs [][]byte
			e=filepath.WalkDir(filepath.Join(structured,d.Name()),func(path string,de os.DirEntry,e error)error{if e!=nil{return e};if !de.IsDir(){paths=append(paths,path)};return nil})
			if e!=nil{t.Fatal(e)};slices.Sort(paths)
			for _,path:=range paths{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};ch:=newCDCChunker(bytes.NewReader(b));for {v,e:=ch.nextView();if e==io.EOF{break};if e!=nil{t.Fatal(e)};recs=append(recs,bytes.Clone(v))};ch.release()}
			all=append(all,panel{"structured-"+d.Name(),recs})
		}
	}
	for _,a:=range all {
		t.Run(a.name,func(t *testing.T) {
			rec:=map[[32]byte][]byte{};var batch []compactCandidate
			for _,b:=range a.recs{sum:=sha256.Sum256(b);if _,ok:=rec[sum];ok{continue};rec[sum]=b;batch=append(batch,compactCandidate{sum:sum,size:int64(len(b))})}
			read:=func(s [32]byte)([]byte,error){b,ok:=rec[s];if !ok{return nil,fmt.Errorf("record absent")};return b,nil}
			c:=newPackCompressor();c.static=packStaticRecords;r,e:=choosePackReference(batch,read,c,nil);if e!=nil{t.Fatal(e)}
			if r==nil{t.Logf("native refused reference, records=%d",len(batch));return}
			var pgOld,pgNew,pgCount,pgWin,relOld,relNew,relCount,relWin int64
			var pgEnc,relEnc time.Duration
			var packOld,packNew int64
			type pair struct{ old, next, plain []byte; page bool; sum [32]byte }
			var pairs []pair
			enc:=new(scEncoder)
			for i,z:=range r.pages {
				b:=r.data[i*refPageSize:min((i+1)*refPageSize,len(r.data))]
				if old,e:=decodeRefPage(z,uint32(len(b)),r.sums[i]);e!=nil||!bytes.Equal(old,b){t.Fatal("baseline page differs")}
				at:=time.Now();v:=enc.block(nil,b);pgEnc+=time.Since(at)
				out:=make([]byte,len(b));if !scDecode(out,v)||!bytes.Equal(out,b){t.Fatal("static page differs")}
				pgCount++;pgOld+=int64(len(z));pgNew+=int64(min(len(z),1+len(v))) // minimum one additional encoding discriminator byte
				if 1+len(v)<len(z){pgWin++;pairs=append(pairs,pair{bytes.Clone(z),bytes.Clone(v),bytes.Clone(b),true,r.sums[i]})}
			}
			c.ref=r
			for _,row:=range batch {
				b:=rec[row.sum];z,k:=c.encode(b);packOld+=int64(len(z));packNew+=int64(len(z));if k!=packCodecRel{continue}
				n,i:=binary.Uvarint(z);if i<=0{t.Fatal("no program length")}
				raw:=make([]byte,int(n));if e:=inflateExact(raw,z[i:],nil);e!=nil{t.Fatal(e)}
				at:=time.Now();v:=enc.block(nil,raw);relEnc+=time.Since(at)
				out:=make([]byte,len(raw));if !scDecode(out,v)||!bytes.Equal(out,raw){t.Fatal("static relative program differs")}
				relCount++;relOld+=int64(len(z));relNew+=int64(min(len(z),i+1+len(v)))
				if i+1+len(v)<len(z){relWin++;packNew-=int64(len(z)-i-1-len(v));pairs=append(pairs,pair{bytes.Clone(z[i:]),bytes.Clone(v),raw,false,[32]byte{}})}
			}
			for trial:=0;trial<4;trial++{
				var elapsed [2]time.Duration
				for step:=0;step<2;step++{
					arm:=(trial+step)%2;at:=time.Now()
					for _,p:=range pairs{
						out:=make([]byte,len(p.plain))
						if arm==0{
							if p.page{v,e:=decodeRefPage(p.old,uint32(len(p.plain)),p.sum);if e!=nil||!bytes.Equal(v,p.plain){t.Fatal("baseline page differs")}}else if e:=inflateExact(out,p.old,nil);e!=nil||!bytes.Equal(out,p.plain){t.Fatal("baseline program differs")}
						}else{
							if !scDecode(out,p.next)||!bytes.Equal(out,p.plain){t.Fatal("candidate decode differs")}
							if p.page&&refPageSum(out)!=p.sum{t.Fatal("candidate page proof differs")}
						}
					}
					elapsed[arm]=time.Since(at)
				}
				t.Logf("decode trial=%d selected=%d stock=%s static=%s",trial,len(pairs),elapsed[0],elapsed[1])
			}
			t.Logf("all payloads incl reference pages=%d/%d",packOld+pgOld,packNew+pgNew)
			t.Logf("records=%d ref=%d pages=%d pages_win=%d page_bytes=%d/%d page_extra_encode=%s rel=%d rel_win=%d rel_bytes=%d/%d rel_extra_encode=%s",len(batch),len(r.data),pgCount,pgWin,pgOld,pgNew,pgEnc,relCount,relWin,relOld,relNew,relEnc)
		})
	}
}
