import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();a=old.index('func discardJournalTail(');b=old.index('\n// replayJournal',a);f=old[a:b]
stock=f.replace('func discardJournalTail(','func discardJournalTailStock3708(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("time";"path/filepath";"os";"io";"crypto/sha256";"encoding/hex";"encoding/json")\n'+stock)
needle='\tjdir := filepath.Dir(journalPath)';assert f.count(needle)==1
f=f.replace(needle,''' if d.Offset<0||d.Size<d.Offset{return nil,errors.New("journal quarantine extent")}
'''+needle)
i=f.index('\n\ttail := make([]byte, rec.Bytes)');j=f.index('\n\tout, err := os.OpenFile',i)
f=f[:i]+f[j:]
i=f.index('\n\tif _, err := out.Write(tail);');j=f.index('\n\tif cerr := out.Close();',i)
f=f[:i]+'''
 // Hash and copy the exact observed extent without a tail-sized allocation.
 // A short underlying source is not a successful quarantine; never cut it.
 h:=sha256.New()
 n,err:=io.CopyN(io.MultiWriter(out,h),io.NewSectionReader(f,d.Offset,rec.Bytes),rec.Bytes)
 if err==nil&&n!=rec.Bytes{err=io.ErrUnexpectedEOF}
 if err==nil{rec.SHA256=hex.EncodeToString(h.Sum(nil));err=out.Sync()}
'''+f[j:]
s=old[:a]+f+old[b:]
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
