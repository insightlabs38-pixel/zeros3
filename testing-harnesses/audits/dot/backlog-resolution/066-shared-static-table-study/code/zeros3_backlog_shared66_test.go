package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)

type sh66Table struct {
 lens [256]uint8
 codes [256]uint16
 lookup [scTab]uint16
 valid bool
 cost int
}
func sh66Build(e *scEncoder, f [256]int32) sh66Table {
 var t sh66Table
 top:=255;for top>0&&f[top]==0{top--}
 if f[top]==0{return t}
 scHuffLens(f[:top+1],scBits,t.lens[:top+1],&e.hs)
 scCodes(t.lens[:top+1],t.codes[:top+1])
 if !scTable(t.lookup[:],t.lens[:top+1],scBits){return t}
 w:=scWriter{b:[]byte{byte(top)}};e.putLens(&w,t.lens[:top+1]);t.cost=len(w.flush());t.valid=true;return t
}
// Shared column's hypothetical wire body: one discriminator, varint byte length, bits.
// All code lengths are recorded once in the bank. No new native wire parser.
func sh66Code(t *sh66Table, a []byte)([]byte,int,bool){
 if !t.valid||len(a)==0{return nil,0,false}
 bits:=0
 for _,b:=range a{n:=int(t.lens[b]);if n==0{return nil,0,false};bits+=n}
 var w scWriter
 for _,b:=range a{w.put(uint64(t.codes[b]),uint(t.lens[b]))}
 v:=w.flush();if len(v)!=(bits+7)/8{panic("bit accounting")}
 return v,1+len(binary.AppendUvarint(nil,uint64(len(v))))+len(v),true
}
func sh66Decode(t *sh66Table,a,out []byte)bool{
 var p uint
 for i:=range out{e:=t.lookup[scLoad(a,p)%scTab];n:=uint(e&63);if n==0{return false};p+=n;if p>uint(len(a))*8{return false};out[i]=byte(e>>8)}
 return (p+7)/8==uint(len(a))
}
type sh66Row struct{raw []byte;old int}
func sh66Group(t *testing.T, label string, rows []sh66Row){
 t.Helper()
 if len(rows)<4{t.Logf("%s: only %d rows; insufficient train/holdout",label,len(rows));return}
 var fs [5][256]int32
 enc:=new(scEncoder)
 columns:=func()[][]byte{return [][]byte{enc.lits,enc.tok,enc.off,enc.lls,enc.mls}}
 train:=0
 for i,r:=range rows{if i%2!=0{continue};train++;enc.block(nil,r.raw);for col,a:=range columns(){for _,b:=range a{fs[col][b]++}}}
 var bank [5]sh66Table
 // 96-byte framing/index/lifetime allowance, plus each bank block's tier-independent length coding.
 bankCost:=96
 for i:=range bank{bank[i]=sh66Build(enc,fs[i]);bankCost+=bank[i].cost+2}
 var old,static,shared,selected,winCols,winRecords,hold int
 var extraEnc,decode time.Duration
 type sample struct{ col int; plain, old, shared []byte };var samples []sample
 for i,r:=range rows{
  if i%2==0{continue};hold++
  raw:=r.raw;z:=enc.block(nil,raw);out:=make([]byte,len(raw));if !scDecode(out,z)||!bytes.Equal(out,raw){t.Fatal("native static decode differs")}
  old+=r.old;baseline:=min(r.old,1+len(z));static+=baseline
  save:=0;var chosen []sample
  for col,a:=range columns(){
   if len(a)==0{continue}
   stock:=enc.arr(nil,a)
   at:=time.Now();b,n,ok:=sh66Code(&bank[col],a);extraEnc+=time.Since(at)
   if !ok||n>=len(stock){continue}
   q:=make([]byte,len(a));at=time.Now();if !sh66Decode(&bank[col],b,q)||!bytes.Equal(a,q){t.Fatal("shared column differs")};decode+=time.Since(at)
   save+=len(stock)-n;winCols++;chosen=append(chosen,sample{col,bytes.Clone(a),bytes.Clone(stock),bytes.Clone(b)})
  }
  // Extra record mode/bank identifier, independent of the per-column discriminator.
  candidate:=min(baseline,2+len(z)-save)
  shared+=candidate
  if candidate<baseline{winRecords++;selected+=save;samples=append(samples,chosen...)}
 }
 for trial:=0;trial<4;trial++{
  var elapsed [2]time.Duration
  for step:=0;step<2;step++{
   arm:=(trial+step)%2;var d scDecoder;at:=time.Now()
   for _,s:=range samples{out:=make([]byte,len(s.plain));if arm==0{left,ok:=d.arr(out,s.old);if !ok||len(left)!=0||!bytes.Equal(out,s.plain){t.Fatal("incumbent column differs")}}else if !sh66Decode(&bank[s.col],s.shared,out)||!bytes.Equal(out,s.plain){t.Fatal("paired shared column differs")}}
   elapsed[arm]=time.Since(at)
  }
  t.Logf("%s decode trial=%d selected_columns=%d incumbent_static=%s shared=%s",label,trial,len(samples),elapsed[0],elapsed[1])
 }
 // All bank bytes charged exclusively against holdout size benefits; no free training amortization.
 t.Logf("%s train=%d hold=%d native=%d static=%d shared=%d bank=%d shared_charged=%d win_cols=%d win_records=%d selected_saved=%d extra_column_encode=%s selected_column_decode=%s",label,train,hold,old,static,shared,bankCost,shared+bankCost,winCols,winRecords,selected,extraEnc,decode)
}
func TestBacklogShared66(t *testing.T){
 root:=os.Getenv("ZEROS3_REF65_STRUCTURED");if root==""{t.Fatal("missing corpus")}
 ds,e:=os.ReadDir(root);if e!=nil{t.Fatal(e)}
 for _,d:=range ds{
  if !d.IsDir(){continue};if _,e=os.Stat(filepath.Join(root,d.Name()+".manifest.tsv"));e!=nil{continue}
  t.Run(d.Name(),func(t *testing.T){
   var paths []string; e:=filepath.WalkDir(filepath.Join(root,d.Name()),func(path string,de os.DirEntry,e error)error{if e!=nil{return e};if !de.IsDir(){paths=append(paths,path)};return nil});if e!=nil{t.Fatal(e)};slices.Sort(paths)
   rec:=map[[32]byte][]byte{};var batch []compactCandidate
   for _,path:=range paths{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};ch:=newCDCChunker(bytes.NewReader(b));for{v,e:=ch.nextView();if e==io.EOF{break};if e!=nil{t.Fatal(e)};sum:=sha256.Sum256(v);if _,ok:=rec[sum];!ok{rec[sum]=bytes.Clone(v);batch=append(batch,compactCandidate{sum:sum,size:int64(len(v))})}};ch.release()}
   read:=func(s [32]byte)([]byte,error){b,ok:=rec[s];if !ok{return nil,fmt.Errorf("record absent")};return b,nil}
   c:=newPackCompressor();c.static=packStaticRecords;r,e:=choosePackReference(batch,read,c,nil);if e!=nil{t.Fatal(e)};if r==nil{t.Log("native refused reference");return}
   var pages,rel []sh66Row
   for i,z:=range r.pages{b:=r.data[i*refPageSize:min((i+1)*refPageSize,len(r.data))];if old,e:=decodeRefPage(z,uint32(len(b)),r.sums[i]);e!=nil||!bytes.Equal(old,b){t.Fatal("page differs")};pages=append(pages,sh66Row{b,len(z)})}
   c.ref=r
   for _,row:=range batch{b:=rec[row.sum];z,k:=c.encode(b);if k!=packCodecRel{continue};n,i:=binary.Uvarint(z);if i<=0{t.Fatal("bad program length")};raw:=make([]byte,int(n));if e:=inflateExact(raw,z[i:],nil);e!=nil{t.Fatal(e)};rel=append(rel,sh66Row{raw,len(z)-i})}
   sh66Group(t,"pages",pages);sh66Group(t,"relative-programs",rel)
  })
 }
}
