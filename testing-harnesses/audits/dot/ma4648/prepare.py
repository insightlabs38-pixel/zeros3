from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace('4628','4648')
a='devBefore:=ma4604WriteBytes(t)'
b='devAfter:=ma4604WriteBytes(t)'
assert s.count(a)==1 and s.count(b)==1
s=s.replace(a,'devBefore:=ma4648Proc(t)').replace(b,'devAfter:=ma4648Proc(t)')
a='process_write_bytes=%d elapsed_ms=%d'
b='devAfter-devBefore,dt.Milliseconds()'
assert s.count(a)==1 and s.count(b)==1
s=s.replace(a,'process_write_bytes=%d write_syscall_bytes=%d write_syscalls=%d cancelled_page_bytes=%d elapsed_ms=%d')
s=s.replace(b,'''devAfter["write_bytes"]-devBefore["write_bytes"],
  devAfter["wchar"]-devBefore["wchar"],devAfter["syscw"]-devBefore["syscw"],
  devAfter["cancelled_write_bytes"]-devBefore["cancelled_write_bytes"],dt.Milliseconds()''')
start=s.index('func ma4604WriteBytes(')
end=s.index('\n}',start)+2
s=s[:start]+'''func ma4648Proc(t *testing.T) map[string]uint64 {
	t.Helper()
	fields:=map[string]uint64{}
	b,e:=os.ReadFile("/proc/self/io")
	if e!=nil{t.Fatal(e)}
	// Use the scanner so the native donor's imports remain stable.
	sc:=bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan(){
		k,v,ok:=strings.Cut(sc.Text(),": ")
		if !ok{continue}
		n,e:=strconv.ParseUint(v,10,64);if e!=nil{t.Fatal(e)}
		fields[k]=n
	}
	if e:=sc.Err();e!=nil{t.Fatal(e)}
	for _,k:=range []string{"write_bytes","wchar","syscw","cancelled_write_bytes"}{
		if _,ok:=fields[k];!ok{t.Fatal("missing process counter",k)}
	}
	return fields
}
'''+s[end:]
dst.write_text(s)
