package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
)

type zlevel1045 struct { level int; check bool; stream bool }
func (z zlevel1045) String() string { return fmt.Sprintf("L%d/check=%t/stream=%t",z.level,z.check,z.stream) }
func encode1045(t *testing.T, body []byte, file string, z zlevel1045) ([]byte,time.Duration) {
 t.Helper()
 args:=[]string{"-q","-T1","-c",fmt.Sprintf("-%d",z.level)}
 if z.check { args=append(args,"--check") } else { args=append(args,"--no-check") }
 if z.stream { args=append(args,"-") } else {args=append(args,file)}
 cmd:=exec.Command("zstd",args...)
 if z.stream {cmd.Stdin=bytes.NewReader(body)}
 var stderr bytes.Buffer;cmd.Stderr=&stderr
 start:=time.Now();out,err:=cmd.Output();elapsed:=time.Since(start)
 if err!=nil {t.Fatalf("encode %v: %v: %s",z,err,stderr.String())}
 return out,elapsed
}
func parse1045(t *testing.T, raw []byte) ([]byte,int,time.Duration) {
 t.Helper()
 var body,units,replay bytes.Buffer
 start:=time.Now()
 res,err:=repZSParse(bytes.NewReader(raw),&body,&units,repZSOptions{repZSLimits:repZstdLimits()})
 if err!=nil {t.Fatal(err)}
 elapsed:=time.Since(start)
 n,err:=repZSReplay(&replay,res.Raw,bytes.NewReader(units.Bytes()),bytes.NewReader(body.Bytes()),repZstdLimits())
 if err!=nil || n!=int64(len(raw)) || !bytes.Equal(replay.Bytes(),raw) {t.Fatalf("native replay mismatch: n=%d want=%d err=%v",n,len(raw),err)}
 return body.Bytes(),len(res.Raw)+units.Len(),elapsed
}
func TestBacklogZstdLevel1045(t *testing.T) {
 w:=os.Getenv("ZEROS3_BACKLOG_1045_ROOT");dir:=t.TempDir()
 oracleFile:=filepath.Join(dir,"input")
 configs:=[]zlevel1045{}
 for _,l:=range []int{3,1,6,9,15} {for _,c:=range []bool{true,false} {for _,s:=range []bool{false,true} {configs=append(configs,zlevel1045{l,c,s})}}}
 files:=[]struct{name,path string}{
 {"go","wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"},
 {"elf","elf116-corpus/rg-15.0.0.elf"},
 {"dex","dex111-corpus/loop-20302.dex"},
 {"hdfs","f49-measure/data/HDFS_2k.log"},
 }
 for _,x:=range files {t.Run(x.name,func(t *testing.T){
   all,err:=os.ReadFile(filepath.Join(w,x.path));if err!=nil{t.Fatal(err)}
   body:=all;if len(body)>524288 {body=body[:524288]}
   if err=os.WriteFile(oracleFile,body,0600);err!=nil{t.Fatal(err)}
   t.Logf("source %s full_sha=%x sample_sha=%x bytes=%d",x.path,sha256.Sum256(all),sha256.Sum256(body),len(body))
   var frames [][]byte; var times []time.Duration
   for _,z:=range configs {raw,dt:=encode1045(t,body,oracleFile,z);frames=append(frames,raw);times=append(times,dt)}
   for i,raw:=range frames {
     got,rp,dt:=parse1045(t,raw);if !bytes.Equal(got,body){t.Fatal("plain differs")}
     var cost time.Duration;match:=-1;ties:=0
     for j,candidate:=range frames{if bytes.Equal(candidate,raw){ties++;if match<0{match=j}}}
     for j:=0;j<=match;j++{cost+=times[j]}
     t.Logf("known actual=%s first=%s ties=%d attempts=%d raw=%d recipe=%d recipe_basis_points=%d encode_ns=%d native_parse_ns=%d modeled_scan_ns=%d sha=%x",configs[i],configs[match],ties,match+1,len(raw),rp,10000*rp/len(raw),times[i],dt,cost,sha256.Sum256(raw))
   }
 })}
 for _,x:=range []string{"sst118/zstd-fixtures/logs.zst","sst118/zstd-fixtures/logs-high.zst","sst118/zstd-fixtures/source.zst"}{t.Run(filepath.Base(x),func(t *testing.T){
   raw,err:=os.ReadFile(filepath.Join(w,x));if err!=nil{t.Fatal(err)}
   body,rp,dt:=parse1045(t,raw)
   if len(body)>16<<20{t.Fatalf("fixture above predeclared local cost bound: %d",len(body))}
   if err=os.WriteFile(oracleFile,body,0600);err!=nil{t.Fatal(err)}
   start:=time.Now();found:="none";scans:=0
   for _,z:=range configs{candidate,_:=encode1045(t,body,oracleFile,z);scans++;if bytes.Equal(raw,candidate){found=z.String();break}}
   t.Logf("prior_frame path=%s sha=%x plain_sha=%x plain=%d raw=%d recipe=%d native_parse_ns=%d exact_match=%s attempts=%d actual_scan_ns=%d",x,sha256.Sum256(raw),sha256.Sum256(body),len(body),len(raw),rp,dt,found,scans,time.Since(start))
 })}
}
