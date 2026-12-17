from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4578PackedBackupHoldout','TestMA4604Ext4BackupHoldout').replace('MA4578 stage','MA4604 stage').replace('MA4578 signed','MA4604 signed')
i=s.index('func TestMA4604Ext4BackupHoldout(t *testing.T){')+len('func TestMA4604Ext4BackupHoldout(t *testing.T){')
s=s[:i]+'''
	p:=os.Getenv("MA4604_STORES")
	if p==""{t.Fatal("missing ext4 workspace path")}
	t.Setenv("TMPDIR",p)
'''+s[i:]
s=s.replace('var x,y runtime.MemStats','var x,y runtime.MemStats\n  devBefore:=ma4604WriteBytes(t)')
s=s.replace('runtime.ReadMemStats(&y)','runtime.ReadMemStats(&y)\n  devAfter:=ma4604WriteBytes(t)')
s=s.replace('alloc=%d elapsed_ms=%d','alloc=%d process_write_bytes=%d elapsed_ms=%d').replace('y.TotalAlloc-x.TotalAlloc,dt.Milliseconds()', 'y.TotalAlloc-x.TotalAlloc,devAfter-devBefore,dt.Milliseconds()')
s=s.replace('"runtime"','"runtime"\n"bufio"\n"strings"\n"strconv"')
s+='''
func ma4604WriteBytes(t *testing.T)uint64{
	f,e:=os.Open("/proc/self/io");if e!=nil{t.Fatal(e)}
	defer f.Close()
	s:=bufio.NewScanner(f)
	for s.Scan(){
		if x,ok:=strings.CutPrefix(s.Text(),"write_bytes: ");ok{
			n,e:=strconv.ParseUint(x,10,64);if e!=nil{t.Fatal(e)}
			return n
		}
	}
	t.Fatal("process write bytes unavailable")
	return 0
}
'''
b.write_text(s)
