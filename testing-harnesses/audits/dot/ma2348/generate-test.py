from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2330'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2330SignedSidecarLayouts','MA2348ProfileWarmOffloadedReads').replace('MA2330 row','MA2348 row')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('"runtime"','"runtime"\n"runtime/pprof"')
repl('defer ma2328Layout.Store(0)','')
repl('for rep := range 3 {','for rep := range 1 {')
repl('for arm := range 4 {','for arm := range 1 {')
repl('ma2328Layout.Store(uint32(mode))','')
repl('[]string{"4k","rotated-4k","whole"}','[]string{"rotated-4k","whole"}')
repl('for seq := range 5 {','''var prof *os.File
                                                defer func(){if prof!=nil{pprof.StopCPUProfile();prof.Close()}}()
                                                for seq := range 65 {
                                                  if seq==1{
                                                    var err error
                                                    prof,err=os.Create(filepath.Join(os.Getenv("MA2348_PROFILES"),tarPath+"-"+kind+".pprof"));mustOK(t,err)
                                                    mustOK(t,pprof.StartCPUProfile(prof))
                                                  }''')
repl('idxSlots:=ma2330LayoutCheck(t,mode)','idxSlots:=len(remoteReadIndexes.m)')
repl('c.CloseIdleConnections()','pprof.StopCPUProfile();mustOK(t,prof.Close());prof=nil\n c.CloseIdleConnections()')
a=s.index('func ma2330LayoutCheck(')
d.write_text(s[:a])
