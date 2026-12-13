from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (r *locRun) readRow(')
b=s.index('\n}\n',a)+3
f=s[a:b]
o='''	var row [locRunRow]byte'''
n='''	if ma2805Pool && r.rows != nil {
		return r.readPooledMappedRow(i,rec)
	}
	var row [locRunRow]byte'''
assert f.count(o)==1
f=f.replace(o,n)
f+="""

var ma2805Pool = os.Getenv("MA2805_SCRATCH") == "pool"
var ma2805RowPool = sync.Pool{New:func()any{return new([locRunRow]byte)}}

func (r *locRun) readPooledMappedRow(i uint32,rec *locRec) error {
	row:=ma2805RowPool.Get().(*[locRunRow]byte)
	err:=r.copyRow(row[:],i)
	if err==nil {
		r.stats.RowsRead.Add(1)
		err=getLocRunRow(row[:],rec)
	}
	// getLocRunRow copies every field into rec. This buffer is never
	// returned, attached to the map or visible after the checksum.
	ma2805RowPool.Put(row)
	if err!=nil{return err}
	return r.checkRow(i,rec)
}
"""
Path(dst).write_text(s[:a]+f+s[b:])
