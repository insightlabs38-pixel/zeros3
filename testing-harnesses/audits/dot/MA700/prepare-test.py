from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA699','MA700').replace('ma699BallastBytes','ma700BallastBytes')
s += '''
func TestMA700LiveStagingLease(t *testing.T){
 l:=newAuthLab(t)
 root:=l.s.root
 cmd:=exec.Command(os.Args[0],"-test.run=^TestMA700BallastProcessCuts$")
 cmd.Env=append(os.Environ(),"MA700_CHILD_DIR="+root,"MA700_CUT=file-sync")
 w,e:=cmd.StdinPipe();mustOK(t,e);defer w.Close()
 pipe,e:=cmd.StdoutPipe();mustOK(t,e);cmd.Stderr=cmd.Stdout
 mustOK(t,cmd.Start());defer func(){_=cmd.Process.Kill();_=cmd.Wait()}()
 sc:=bufio.NewScanner(pipe);seen:=false
 for sc.Scan(){if strings.TrimSpace(sc.Text())=="MA700 barrier file-sync" {seen=true;break}}
 if !seen{t.Fatal("writer did not establish staging")}
 tmp:=filepath.Join(root,spaceBallastName+".tmp")
 before,e:=os.Stat(tmp);mustOK(t,e)
 if l.s.releaseBallast("live lock control"){t.Fatal("claimed to release a live staging writer")}
 after,e:=os.Stat(tmp);mustOK(t,e)
 if !os.SameFile(before,after){t.Fatal("staging inode replaced")}
 mustOK(t,cmd.Process.Kill())
 er:=cmd.Wait()
 if x,ok:=er.(*exec.ExitError);!ok||x.ProcessState.Sys().(syscall.WaitStatus).Signal()!=syscall.SIGKILL{t.Fatalf("writer not killed: %v",er)}
 if !l.s.releaseBallast("abandoned after writer exited"){t.Fatal("did not release now-orphan reserve")}
 if _,e:=os.Stat(tmp);!os.IsNotExist(e){t.Fatalf("staging still visible: %v",e)}
}
func TestMA700SpecialFileIsNotOrphan(t *testing.T){
 l:=newAuthLab(t)
 p:=filepath.Join(l.s.root,"owned-decoy")
 tmp:=filepath.Join(l.s.root,spaceBallastName+".tmp")
 mustOK(t,os.WriteFile(p,[]byte("keep this"),0600))
 mustOK(t,os.Symlink(p,tmp))
 if l.s.releaseBallast("irrelevant staging type"){t.Fatal("nonregular staging claimed")}
 raw,e:=os.ReadFile(p);mustOK(t,e)
 if string(raw)!="keep this"{t.Fatal("unrelated backing content changed")}
 if q,e:=os.Lstat(tmp);e!=nil||q.Mode()&os.ModeSymlink==0{t.Fatalf("special staging entry changed: %v",e)}
}
'''
Path(argv[2]).write_text(s)
