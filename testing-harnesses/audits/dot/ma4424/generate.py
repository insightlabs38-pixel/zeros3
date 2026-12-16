from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace('"os"', '"os"\n"os/exec"')
s=s.replace('func TestMA4418CarryAndReopen(t *testing.T) {', '''func TestMA4424Carried(t *testing.T){ ma4424Crash(t,hookMaintCarried) }
func TestMA4424Retired(t *testing.T){ ma4424Crash(t,hookMaintRetired) }
func TestMA4424CrashChild(t *testing.T){
 dir,cut:=os.Getenv("MA4424_DIR"),os.Getenv("MA4424_POINT")
 if dir==""{t.Skip("subprocess only")}
 if cut!=hookMaintCarried&&cut!=hookMaintRetired{t.Fatal("unexpected cut")}
 s,e:=openStoreWith(dir,true,true,true);ok4396(t,e)
 defer s.Close()
 testHook=func(point string){if point==cut{fmt.Println("MA4424 abrupt exit at",point);os.Exit(73)}}
 opt:=defaultMaintOptions();opt.Placement=true;opt.MaxSourcePacks=0;opt.MaxRewriteBytes=0;opt.Wait=30*time.Second
 s.maintMu.Lock();defer s.maintMu.Unlock()
 _,e=s.maintainPass(t.Context(),opt);ok4396(t,e)
 t.Fatal("cut did not fire",cut)
}
func ma4424Crash(t *testing.T,cut string) {''')
s=s.replace('MA4418 carry','MA4424 diagnostic').replace('MA4418 exact signed remote reads after reopen','MA4424 exact signed remote reads after retry')
a=s.index('\topt := defaultMaintOptions()')
b=s.index('\n\tfor k, v := range bodies',a)
s=s[:a]+'''    finish()
	cmd:=exec.CommandContext(t.Context(),os.Args[0],"-test.run=^TestMA4424CrashChild$","-test.v")
	cmd.Env=append(os.Environ(),"MA4424_DIR="+dir,"MA4424_POINT="+cut)
	out,e:=cmd.CombinedOutput()
	ex,ok:=e.(*exec.ExitError)
	if !ok||ex.ExitCode()!=73||!bytes.Contains(out,[]byte("MA4424 abrupt exit at "+cut)){t.Fatalf("child exit: %v %s",e,out)}
	open()
	for k,v:=range bodies{if got:=req(http.MethodGet,k,nil);!bytes.Equal(got,v){t.Fatal("before retry signed data changed",cut,k)}}
	res,e:=s.Verify(true);ok4396(t,e)
	if !res.OK(){t.Fatal("reopen deep verify",cut,res.Issues)}
	t.Logf("MA4424 exact signed reads before retry: %s",cut)
	opt:=defaultMaintOptions();opt.Placement=true;opt.MaxSourcePacks=0;opt.MaxRewriteBytes=0;opt.Wait=30*time.Second
	s.maintMu.Lock()
	rep,e:=s.maintainPass(t.Context(),opt)
	s.maintMu.Unlock()
	ok4396(t,e)
	t.Logf("MA4424 retry %s objects=%d wrote=%d",cut,rep.RemoteCleanObjects,rep.PacksWritten)
	finish();open()
	res,e=s.Verify(true);ok4396(t,e)
	if !res.OK(){t.Fatal("retry deep verify",cut,res.Issues)}
'''+s[b:]
p.write_text(s)
