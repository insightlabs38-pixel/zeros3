//go:build linux

package main

import(
 "bufio"
 "fmt"
 "io"
 "os"
 "os/exec"
 "strings"
 "testing"
)

func TestMA2247RemoteOrigin(t *testing.T){
 if os.Getenv("ZEROS3_MA2247_ROLE")!="origin"{t.Skip("isolated measurement child only")}
 r:=newDF22Remote(t)
 fmt.Printf("MA2247_ORIGIN %s %s\n",r.url,r.bucket)
 _,e:=io.Copy(io.Discard,os.Stdin)
 mustOK(t,e)
}
type ma2247Remote struct{url,bucket string}
func ma2247StartOrigin(t *testing.T) ma2247Remote {
 t.Helper()
 program,e:=os.Executable();mustOK(t,e)
 cmd:=exec.Command(program,"-test.run=^TestMA2247RemoteOrigin$","-test.timeout=140s")
 cmd.Env=append(os.Environ(),"ZEROS3_MA2247_ROLE=origin")
 cmd.Stderr=os.Stderr
 in,e:=cmd.StdinPipe();mustOK(t,e)
 out,e:=cmd.StdoutPipe();mustOK(t,e)
 mustOK(t,cmd.Start())
 t.Cleanup(func(){_ = in.Close();if e:=cmd.Wait();e!=nil{t.Errorf("isolated real origin: %v",e)}})
 scan:=bufio.NewScanner(out)
 for scan.Scan(){
  f:=strings.Fields(scan.Text())
  if len(f)==3&&f[0]=="MA2247_ORIGIN"{
   go func(){for scan.Scan(){}}()
   t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID","AKIADF22REMOTEACCESS1")
   t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY","DF22RemoteSecretKeyForZeroS3Tests012345")
   return ma2247Remote{f[1],f[2]}
  }
 }
 t.Fatalf("isolated origin did not become ready: %v",scan.Err())
 return ma2247Remote{}
}
