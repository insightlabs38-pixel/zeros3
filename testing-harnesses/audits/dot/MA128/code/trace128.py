from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func verifyPackFileReport(')
j=s.index('// verifyPackExact gates',i)
x=s[i:j].replace('io.LimitReader(f,','io.LimitReader(countReader128{f},',1)
assert 'countReader128{f}' in x
s=s[:i]+x+s[j:]+'''
type countReader128 struct{ src io.Reader }
func (r countReader128) Read(p []byte)(int,error){
	n,e:=r.src.Read(p)
	if n>0{traceCalls128++;traceBytes128+=int64(n)}
	return n,e
}
'''
Path(sys.argv[2]).write_text(s)
