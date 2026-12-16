from pathlib import Path
import sys,subprocess
a,b=map(Path,sys.argv[1:]);s=subprocess.run(["gofmt"],input=a.read_text(),text=True,capture_output=True,check=True).stdout
s=s.replace('func TestSQLite4372SingleCold','func TestSQLite4376CPU')
s=s.replace('"runtime"','"runtime"\n "syscall"\n "time"')
x='for arm := 0; arm < 2; arm++ {';assert s.count(x)==1
s=s.replace(x,'''for round:=0;round<5;round++{for j:=0;j<2;j++{
                arm:=(round+j)&1''')
x='runtime.ReadMemStats(&a)' ;assert s.count(x)==1
s=s.replace(x,'''runtime.ReadMemStats(&a)
    var before,after syscall.Rusage
    if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&before);err!=nil{t.Fatal(err)}
    start:=time.Now()''')
x='runtime.ReadMemStats(&b)';assert s.count(x)==1
s=s.replace(x,'''elapsed:=time.Since(start)
                if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&after);err!=nil{t.Fatal(err)}
                cpu:=after.Utime.Nano()+after.Stime.Nano()-before.Utime.Nano()-before.Stime.Nano()
                runtime.ReadMemStats(&b)''')
x='t.Logf("cold roster off=%d same_call=%t arm=%d alloc=%d calls=64", off, repeat, arm, b.TotalAlloc-a.TotalAlloc)'
assert s.count(x)==1
s=s.replace(x,'''t.Logf("roster CPU off=%d same_call=%t round=%d arm=%d alloc=%d cpu_ns=%d wall_ns=%d",off,repeat,round,arm,b.TotalAlloc-a.TotalAlloc,cpu,elapsed.Nanoseconds())
}''')
b.write_text(s)
