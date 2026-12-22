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
type sh66Row struct{raw []byte;old int; stored []byte; page bool; sum [32]byte}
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
 for i:=range bank{bank[i]=sh66Build(enc,fs[i])}
 wire:=sh68BankWire(enc,&bank);bankCost+=len(wire)
 loaded,ok:=sh68BankRead(wire);if !ok{t.Fatal("bank wire refused")};bank=loaded
 var old,static,shared,selected,winCols,winRecords,hold int
 var extraEnc,decode time.Duration
 type sample struct{ col int; plain, old, shared []byte; four bool };var samples []sample
 type blockPair struct{raw,old,static,shared []byte;page bool;sum [32]byte};var blocks []blockPair
 for i,r:=range rows{
  if i%2==0{continue};hold++
  raw:=r.raw;z:=enc.block(nil,raw);out:=make([]byte,len(raw));if !scDecode(out,z)||!bytes.Equal(out,raw){t.Fatal("native static decode differs")}
  old+=r.old;baseline:=min(r.old,1+len(z));static+=baseline
  save:=0;var chosen []sample;newBlock:=binary.AppendUvarint(nil,uint64(len(enc.lits)));newBlock=binary.AppendUvarint(newBlock,uint64(len(enc.tok)))
  for col,a:=range columns(){
   if len(a)==0{continue}
   stock:=enc.arr(nil,a)
   at:=time.Now()
   b,n,ok:=sh66Code(&bank[col],a)
   four:=false
   if len(a)>=512{if q,m,good:=sh70Code4(&bank[col],a);good&&m<len(stock){b,n,ok,four=q,m,true,true}}
   extraEnc+=time.Since(at)
   if !ok||n>=len(stock){newBlock=append(newBlock,stock...);continue}
   q:=make([]byte,len(a));at=time.Now();if !sh70Compare(&bank[col],b,q,four)||!bytes.Equal(a,q){t.Fatal("shared column differs")};decode+=time.Since(at)
   save+=len(stock)-n;winCols++;chosen=append(chosen,sample{col,bytes.Clone(a),bytes.Clone(stock),bytes.Clone(b),four})
   if four{newBlock=append(newBlock,5);newBlock=append(newBlock,b...)}else{newBlock=append(newBlock,4);newBlock=binary.AppendUvarint(newBlock,uint64(len(b)));newBlock=append(newBlock,b...)}
  }
  for j:=range enc.x{newBlock=append(newBlock,enc.x[j].b...)}
  if len(newBlock)!=len(z)-save{t.Fatalf("block accounting %d != %d-%d",len(newBlock),len(z),save)}
  // Extra record mode/bank identifier, independent of the per-column discriminator.
  candidate:=min(baseline,2+len(z)-save)
  shared+=candidate
  if candidate<baseline{
   winRecords++;selected+=save;samples=append(samples,chosen...)
   decoded:=make([]byte,len(raw));if !sh68Block(decoded,newBlock,&bank)||!bytes.Equal(decoded,raw){t.Fatal("whole shared block differs")}
   blocks=append(blocks,blockPair{bytes.Clone(raw),bytes.Clone(r.stored),bytes.Clone(z),bytes.Clone(newBlock),r.page,r.sum})
  }
 }
 for trial:=0;trial<4;trial++{
  var elapsed [2]time.Duration
  for step:=0;step<2;step++{
   arm:=(trial+step)%2;var d scDecoder;at:=time.Now()
   for _,s:=range samples{out:=make([]byte,len(s.plain));if arm==0{left,ok:=d.arr(out,s.old);if !ok||len(left)!=0||!bytes.Equal(out,s.plain){t.Fatal("incumbent column differs")}}else if !sh70Compare(&bank[s.col],s.shared,out,s.four)||!bytes.Equal(out,s.plain){t.Fatal("paired shared column differs")}}
   elapsed[arm]=time.Since(at)
  }
  t.Logf("%s decode trial=%d selected_columns=%d incumbent_static=%s shared=%s",label,trial,len(samples),elapsed[0],elapsed[1])
 }
 for trial:=0;trial<4;trial++{
  var elapsed [3]time.Duration
  for step:=0;step<3;step++{
   arm:=(trial+step)%3;at:=time.Now()
   for _,s:=range blocks{
    out:=make([]byte,len(s.raw))
    switch arm{
    case 0: if s.page{v,e:=decodeRefPage(s.old,uint32(len(out)),s.sum);if e!=nil||!bytes.Equal(v,s.raw){t.Fatal("old page differs")};continue}else if e:=inflateExact(out,s.old,nil);e!=nil{t.Fatal(e)}
    case 1: if !scDecode(out,s.static){t.Fatal("static block decode")}
    case 2: if !sh68Block(out,s.shared,&bank){t.Fatal("shared block decode")}
    }
    if s.page&&refPageSum(out)!=s.sum{t.Fatal("page digest differs")}
    if !bytes.Equal(out,s.raw){t.Fatal("full block differs")}
   }
   elapsed[arm]=time.Since(at)
  }
  t.Logf("%s full block decode trial=%d chosen=%d incumbent=%s static=%s shared=%s",label,trial,len(blocks),elapsed[0],elapsed[1],elapsed[2])
 }
 // All bank bytes charged exclusively against holdout size benefits; no free training amortization.
 t.Logf("%s train=%d hold=%d native=%d static=%d shared=%d bank=%d shared_charged=%d win_cols=%d win_records=%d selected_saved=%d extra_column_encode=%s selected_column_decode=%s",label,train,hold,old,static,shared,bankCost,shared+bankCost,winCols,winRecords,selected,extraEnc,decode)
}
func TestBacklogShared70(t *testing.T){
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
   for i,z:=range r.pages{b:=r.data[i*refPageSize:min((i+1)*refPageSize,len(r.data))];if old,e:=decodeRefPage(z,uint32(len(b)),r.sums[i]);e!=nil||!bytes.Equal(old,b){t.Fatal("page differs")};pages=append(pages,sh66Row{b,len(z),bytes.Clone(z),true,r.sums[i]})}
   c.ref=r
   for _,row:=range batch{b:=rec[row.sum];z,k:=c.encode(b);if k!=packCodecRel{continue};n,i:=binary.Uvarint(z);if i<=0{t.Fatal("bad program length")};raw:=make([]byte,int(n));if e:=inflateExact(raw,z[i:],nil);e!=nil{t.Fatal(e)};rel=append(rel,sh66Row{raw,len(z)-i,bytes.Clone(z[i:]),false,[32]byte{}})}
   sh66Group(t,"pages",pages);sh66Group(t,"relative-programs",rel)
  })
 }
}

// Independent prototype: optional bank tag inside existing static columns;
// no native pack codec or feature is altered.
func sh68Arr(d *scDecoder,t *sh66Table,out,b []byte)([]byte,bool){
 if len(out)==0{return b,true}
 if len(b)<1{return d.arr(out,b)}
 if b[0]==5{return sh70Decode4(t,b[1:],out)}
 if b[0]!=4{return d.arr(out,b)}
 n,w:=binary.Uvarint(b[1:]);if w<=0||n>uint64(len(b)-1-w)||!t.valid{return nil,false}
 at:=1+w;end:=at+int(n)
 if !sh66Decode(t,b[at:end],out){return nil,false};return b[end:],true
}
func sh68Block(out,b []byte,bank *[5]sh66Table) bool {
 d:=scDecoders.Get().(*scDecoder);defer scDecoders.Put(d)
	nl, w := binary.Uvarint(b)
	if w <= 0 || nl > uint64(len(out)) {
		return false
	}
	b = b[w:]
	ns, w := binary.Uvarint(b)
	if w <= 0 || ns > uint64(len(out))/2 || ns >= 1<<21 {
		return false
	}
	b = b[w:]
	if ns == 0 {
		b, ok := sh68Arr(d,&bank[0],out,b)
		return ok && len(b) == 0 && nl == uint64(len(out))
	}
	d.lits, d.tok = scGrow(d.lits, int(nl)), scGrow(d.tok, int(ns))
	b, ok := sh68Arr(d,&bank[0],d.lits[:nl],b)
	if !ok {
		return false
	}
	tok := d.tok[:ns]
	if b, ok = sh68Arr(d,&bank[1],tok,b); !ok {
		return false
	}
	// What the tokens add up to fixes the size of the other columns, and checks every length at once.
	var fields, bytes uint64
	for _, t := range tok {
		fields += scTokFields[t]
		bytes += scTokBytes[t]
	}
	ns1 := [3]int{int(fields & (1<<21 - 1)), int(fields >> 21 & (1<<21 - 1)), int(fields >> 42)}
	sum, lit := int(uint32(bytes)), int(bytes>>32)
	for i, n := range ns1 {
		d.cls[i] = scGrow(d.cls[i], n)[:n]
		if b, ok = sh68Arr(d,&bank[i+2],d.cls[i],b); !ok {
			return false
		}
	}
	// New distances go to the end of dist, where resolving the repeated ones in place never overtakes them.
	d.dist = slices.Grow(d.dist[:0], len(tok))[:len(tok)]
	d.lls, d.mls = slices.Grow(d.lls[:0], ns1[1]+1)[:ns1[1]], slices.Grow(d.mls[:0], ns1[2]+1)[:ns1[2]]
	fresh := d.dist[len(tok)-ns1[0]:]
	if b, ok = scValues(fresh, d.cls[0], &scDistTab, 2, b); !ok {
		return false
	}
	if b, ok = scValues(d.lls, d.cls[1], &scLenTab, 0, b); !ok {
		return false
	}
	if b, ok = scValues(d.mls, d.cls[2], &scLenTab, 0, b); !ok || len(b) > 0 {
		return false
	}
	for _, v := range d.lls {
		lit += int(v)
	}
	for _, v := range d.mls {
		sum += int(v)
	}
	if lit > int(nl) || lit+sum > len(out) || int(nl)-lit != len(out)-lit-sum {
		return false
	}
	scRepeats(d.dist, fresh, tok)
	return scCopy(out, d.lits, int(nl), tok, d.dist, d.lls[:len(d.lls)+1], d.mls[:len(d.mls)+1])
}


func sh68BankWire(e *scEncoder,bank *[5]sh66Table)[]byte{
 var wire []byte
 for i:=range bank{
  t:=&bank[i];if !t.valid{wire=append(wire,0);continue}
  top:=255;for top>0&&t.lens[top]==0{top--}
  w:=scWriter{b:[]byte{byte(top)}};e.putLens(&w,t.lens[:top+1]);b:=w.flush()
  wire=binary.AppendUvarint(wire,uint64(len(b)));wire=append(wire,b...)
 }
 return wire
}
func sh68BankRead(wire []byte)([5]sh66Table,bool){
 var bank [5]sh66Table
 for i:=range bank{
  n,k:=binary.Uvarint(wire);if k<=0||n>uint64(len(wire)-k){return bank,false}
  wire=wire[k:];if n==0{continue}
  v:=wire[:n];wire=wire[n:];top:=int(v[0])+1
  t:=&bank[i];pos,ok:=scGetLens(v,8,t.lens[:top]);if !ok||uint64((pos+7)/8)!=n||!scTable(t.lookup[:],t.lens[:top],scBits){return bank,false}
  scCodes(t.lens[:top],t.codes[:top]);t.valid=true;t.cost=int(n)
 }
 return bank,len(wire)==0
}

// Four streams share a single prebuilt table; carry lengths before the bitstreams.
func sh70Code4(t *sh66Table,a []byte)([]byte,int,bool){
 if !t.valid||len(a)<16{return nil,0,false}
 q:=(len(a)+3)/4;var lens,body []byte
 for i:=0;i<4;i++{
  var w scWriter
  for _,b:=range a[i*q:min((i+1)*q,len(a))]{n:=t.lens[b];if n==0{return nil,0,false};w.put(uint64(t.codes[b]),uint(n))}
  z:=w.flush();lens=binary.AppendUvarint(lens,uint64(len(z)));body=append(body,z...)
 }
 v:=append(lens,body...);return v,1+len(v),true
}
func sh70Decode4(t *sh66Table,b,out []byte)([]byte,bool){
 if !t.valid||len(out)<16{return nil,false}
 var pos,end [4]uint;var at uint
 for i:=0;i<4;i++{
  n,w:=binary.Uvarint(b);if w<=0||n>uint64(len(b)){return nil,false}
  b=b[w:];pos[i]=at;at+=uint(n);end[i]=at
 }
 if at>uint(len(b)){return nil,false}
 data,rest:=b[:at],b[at:]
 for i:=range pos{pos[i]<<=3}
 q:=(len(out)+3)/4
 done:=scStreams(out[:q],out[q:2*q],out[2*q:3*q],out[3*q:],data,&pos,&t.lookup)
 for i:=0;i<4;i++{
  v,p:=out[i*q:min((i+1)*q,len(out))],pos[i]
  for j:=done;j<len(v);{
   w:=scLoad(data,p)
   for range min(5,len(v)-j){e:=t.lookup[w%scTab];n:=e&63;if n==0{return nil,false};w>>=n;p+=uint(n);v[j]=byte(e>>8);j++}
  }
  if (p+7)/8!=end[i]{return nil,false}
 }
 return rest,true
}
func sh70Compare(t *sh66Table,raw,out []byte,four bool)bool{
 if !four{return sh66Decode(t,raw,out)}
 rest,ok:=sh70Decode4(t,raw,out);return ok&&len(rest)==0
}
