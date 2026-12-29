import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func discardJournalTail(');b=old.index('\nfunc ',a+1);f=old[a:b]
stock=f.replace('func discardJournalTail(','func discardJournalTailStock3770(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("os";"errors";"io";"time";"path/filepath";"crypto/sha256";"encoding/hex";"encoding/json")\n'+stock)
helper='''// journalTailCopy writes a new quarantine file sparsely only for complete
// all-zero buffers. The caller hashes the full logical bytes separately and
// sets the exact logical size before syncing the file.
type journalTailCopy struct {
 out *os.File
 sparse bool
}
func (w *journalTailCopy) Write(p []byte)(int,error){
 if len(p)>0 && volIsZero(p) {
  if _,err:=w.out.Seek(int64(len(p)),io.SeekCurrent);err!=nil{return 0,err}
  w.sparse=true
  return len(p),nil
 }
 return w.out.Write(p)
}

'''
anchor='n, err := io.CopyN(io.MultiWriter(out, h), io.NewSectionReader(f, d.Offset, rec.Bytes), rec.Bytes)'
assert f.count(anchor)==1;f=f.replace(anchor,'''sparse := &journalTailCopy{out:out}
	n, err := io.CopyN(io.MultiWriter(sparse, h), io.NewSectionReader(f, d.Offset, rec.Bytes), rec.Bytes)''',1)
anchor='''	if err == nil {
		rec.SHA256 = hex.EncodeToString(h.Sum(nil))
		err = out.Sync()
	}'''
assert f.count(anchor)==1;f=f.replace(anchor,''' 	if err == nil && sparse.sparse {
		err = out.Truncate(rec.Bytes) // required if the last writes were holes
	}
	if err == nil {
		rec.SHA256 = hex.EncodeToString(h.Sum(nil))
		err = out.Sync()
	}''',1)
comment=old.rfind('// discardJournalTail moves',0,a);assert comment>=0
s=old[:comment]+helper+old[comment:a]+f+old[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
