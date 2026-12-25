package main

import(
 "bytes"
 "compress/gzip"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "testing"
 "time"
)
func goflate1026(b []byte,l int)(*repDFStream,int,time.Duration,error){
 var z bytes.Buffer;st:=time.Now();w,e:=gzip.NewWriterLevel(&z,l);if e!=nil{return nil,0,0,e}
 if _,e=w.Write(b);e!=nil{return nil,0,0,e};if e=w.Close();e!=nil{return nil,0,0,e};elapsed:=time.Since(st)
 off,s,e:=splitTranslationGzip(z.Bytes());if e!=nil{return nil,0,0,e}
 if !bytes.Equal(b,s.Plain){return nil,0,0,fmt.Errorf("native plaintext mismatch")}
 p,e:=s.Bytes();if e!=nil||!bytes.Equal(p,z.Bytes()[off:len(z.Bytes())-8]){return nil,0,0,fmt.Errorf("native stream replay mismatch: %v",e)}
 return s,z.Len(),elapsed,nil
}
func gotokens1026(s *repDFStream,off int,lo,hi int)map[int]repDFToken{
 t:=map[int]repDFToken{}
 for _,b:=range s.Blocks{
  a:=off+b.PlainOff;if a>=hi||a+b.PlainLen<=lo{continue}
  if b.Kind==repDFStored{for i:=max(lo,a);i<min(hi,a+b.PlainLen);i++{t[i]=repDFLiteral(s.Plain[i-off])};continue}
  for _,x:=range b.Tokens{if a>=lo&&a<hi{t[a]=x};a+=repIRtokenPlain(x)}
 }
 return t
}
func TestBacklogGoForget1026(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1026_ROOT")
 paths:=[]string{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt","wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt","elf116-corpus/rg-14.1.1.elf","dex111-corpus/kiss-228.dex"}
 for _,f:=range paths{
  raw,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)}
  // Fixed 512 KiB interior source slices, independently generated.
  n:=min(512<<10,len(raw));o:=(len(raw)-n)/3;raw=raw[o:o+n]
  for _,l:=range []int{1,3,4,6,7,9}{
   s,nz,baseNs,e:=goflate1026(raw,l);if e!=nil{t.Fatal(e)}
   var blocks []repDFBlock;for _,b:=range s.Blocks{if b.PlainLen>0{blocks=append(blocks,b)}}
   if len(blocks)<3{t.Logf("goforget1026 no interior fixture=%s level=%d blocks=%d",f,l,len(blocks));continue}
   indices:=[]int{min(2,len(blocks)-2),len(blocks)-2};if indices[0]==indices[1]{indices=indices[:1]};sort.Ints(indices)
   for _,target:=range indices{
    b:=blocks[target];lo,hi:=b.PlainOff,b.PlainOff+b.PlainLen;oracle:=gotokens1026(s,0,lo,hi)
    for _,warm:=range []int{0,1,2,4}{
     from:=blocks[max(0,target-warm)].PlainOff
     end:=len(raw) // identical remaining lookahead to avoid artificial final-state differences
     cut,_,elapsed,e:=goflate1026(raw[from:end],l);if e!=nil{t.Fatal(e)}
     got:=gotokens1026(cut,from,lo,hi);same,absent,extra:=0,0,0
     for off,x:=range oracle{if y,ok:=got[off];!ok{absent++}else if x==y{same++}}
     for off:=range got{if _,ok:=oracle[off];!ok{extra++}}
     exactBlock,exactTree:=false,false
     for _,q:=range cut.Blocks{if from+q.PlainOff==lo && q.PlainLen==b.PlainLen && q.Kind==b.Kind{exactBlock=reflect.DeepEqual(q.Tokens,b.Tokens);exactTree=reflect.DeepEqual(q.LitLens,b.LitLens)&&reflect.DeepEqual(q.DistLens,b.DistLens)&&reflect.DeepEqual(q.CLSyms,b.CLSyms);break}}
     t.Logf("goforget1026 source=%s level=%d target=%d kind=%s orig_stored=%d block_bytes=%d original_tokens=%d same_at_offset=%d absent=%d extra=%d warm_blocks=%d warm_bytes=%d exact_block_tokens=%t exact_tree=%t whole_encode_ns=%d restart_ns=%d",f,l,target,b.Kind,nz,b.PlainLen,len(oracle),same,absent,extra,warm,lo-from,exactBlock,exactTree,baseNs.Nanoseconds(),elapsed.Nanoseconds())
    }
   }
  }
 }
}
