from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2343'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2343MetadataBorrowInteraction','MA2346ColdWholeAttribution').replace('MA2343 row','MA2346 row')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('"sync/atomic"','"sync/atomic"\n"syscall"')
repl('for rep := range 3 {','for rep := range 7 {')
repl('mode := (rep + arm) % 5','mode := (rep*3 + arm) % 5')
repl('[]int{0,2048}','[]int{0}')
repl('[]int{8}','[]int{1,8}')
repl('[]string{"4k","rotated-4k","whole"}','[]string{"whole"}')
repl('runtime.ReadMemStats(&m0)','''runtime.ReadMemStats(&m0)
 var stat0,stat1 syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&stat0))''')
repl('runtime.ReadMemStats(&m1)','''runtime.ReadMemStats(&m1)
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&stat1))''')
repl('span_bytes=%d alloc=', 'span_bytes=%d minflt=%d majflt=%d involuntary=%d alloc=')
repl('ma2343SpanCharge(t,ss.ccache),m1.TotalAlloc','ma2343SpanCharge(t,ss.ccache),stat1.Minflt-stat0.Minflt,stat1.Majflt-stat0.Majflt,stat1.Nivcsw-stat0.Nivcsw,m1.TotalAlloc')
d.write_text(s)
