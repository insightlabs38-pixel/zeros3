from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1249/src/ma1249_test.go').read_text().replace('ma1249','ma1252').replace('MA1249SinglePackPasses','MA1252ClientAllocation')
s=s.replace('"bytes"','"bufio"\n"bytes"').replace('"os"','"os"\n"os/exec"').replace('"sync/atomic"','"strings"\n"sync/atomic"')
a=s.index('func TestMA1252ClientAllocation')
src='''func TestMA1252LoopbackOrigin(t *testing.T){
 if os.Getenv("MA1252_CHILD")!="1"{t.Skip("fixture subprocess only")}
 origin:=newDF22Remote(t)
 fmt.Println("MA1252_LOOPBACK "+origin.url)
 if _,e:=io.Copy(io.Discard,os.Stdin);e!=nil{t.Fatal(e)}
}
func ma1252Origin(t *testing.T)*df22Remote{
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute)
 command:=exec.CommandContext(ctx,os.Args[0],"-test.run=^TestMA1252LoopbackOrigin$","-test.v")
 command.Env=append(os.Environ(),"MA1252_CHILD=1")
 command.Stderr=os.Stderr
 stdin,e:=command.StdinPipe();mustOK(t,e)
 stdout,e:=command.StdoutPipe();mustOK(t,e)
 mustOK(t,command.Start())
 ready:=make(chan string,1);reader:=make(chan struct{})
 go func(){
  defer close(reader);defer close(ready)
  s:=bufio.NewScanner(stdout)
  for s.Scan(){
   if u,ok:=strings.CutPrefix(s.Text(),"MA1252_LOOPBACK ");ok{ready<-u}
  }
 }()
 t.Cleanup(func(){
  stdin.Close()
  <-reader
  if e:=command.Wait();e!=nil{t.Error(e)}
  cancel()
 })
 var endpoint string
 select{
 case endpoint=<-ready:
 case <-time.After(12*time.Second):t.Fatal("test origin start timed out")
 }
 if !strings.HasPrefix(endpoint,"http://127.0.0.1:"){t.Fatal("missing loopback setup",endpoint)}
 t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID","AKIADF22REMOTEACCESS1")
 t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY","DF22RemoteSecretKeyForZeroS3Tests012345")
 return &df22Remote{url:endpoint,bucket:"remote-packs"}
}

'''
s=s[:a]+src+s[a:]
a=s.index('			for pair := range 5')
s=s[:a]+'   backend:=ma1252Origin(t)\n'+s[a:]
s=s.replace('backend := newDF22Remote(t)\n','')
s=s.replace('df22Init(t, root, backend, "ma1252")','df22Init(t,root,backend,fmt.Sprintf("ma1252-%d-%d",pair,mode))')
(p/'src/ma1252_test.go').write_text(s)
