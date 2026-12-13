from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (r *locRun) readRow(')
b=s.index('\n}\n',a)+3
f=s[a:b]
old='''	var row [locRunRow]byte'''
new='''	if ma2799Stack && r.rows != nil {
		return r.readMappedStackRow(i,rec)
	}
	var row [locRunRow]byte'''
assert f.count(old)==1
f=f.replace(old,new)
tail='''	r.stats.RowsRead.Add(1)
	if err := getLocRunRow(row[:], rec); err != nil {
		return err
	}
	return r.checkRow(i, rec)'''
assert f.count(tail)==1
f=f.replace(tail,'''	return r.decodeReadRow(i,row[:],rec)
}

var ma2799Stack=os.Getenv("MA2799_SCRATCH")=="stack"

func (r *locRun) readMappedStackRow(i uint32,rec *locRec) error {
	// Keep the mapped-row buffer out of os.File.ReadAt's escape scope.
	var row [locRunRow]byte
	if err:=r.copyRow(row[:],i);err!=nil{return err}
	return r.decodeReadRow(i,row[:],rec)
}

func (r *locRun) decodeReadRow(i uint32,row []byte,rec *locRec) error {
'''+tail.replace('getLocRunRow(row[:], rec)','getLocRunRow(row, rec)'))
Path(dst).write_text(s[:a]+f+s[b:])
