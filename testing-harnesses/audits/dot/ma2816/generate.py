from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func scanPackLayout(')
b=s.index('\n}\n',a)+3
f=s[a:b]
decl='''func scanPackLayout(f io.ReaderAt, size int64, br *bufio.Reader, start func(n uint64), visit func(i uint64, e *packEntry) error) ([32]byte, error) {'''
assert f.count(decl)==1
f=f.replace(decl,decl+'''
	return scanPackLayoutCRC(f,size,br,start,visit,nil)
}

func scanPackLayoutCRC(f io.ReaderAt,size int64,br *bufio.Reader,start func(n uint64),visit func(i uint64,e *packEntry)error,observedCRC *uint32)([32]byte,error){''')
assert f.count('\treturn bodySHA, nil')==1
f=f.replace('\treturn bodySHA, nil','''	if observedCRC!=nil {*observedCRC=crc}
	return bodySHA, nil''')
s=s[:a]+f+s[b:]
a=s.index('func verifyPackStaged(')
b=s.index('\n}\n',a)+3
f=s[a:b]
o='''	footerSHA, err := scanPackLayout(f, st.Size(), nil, func(c uint64) { seen.reset(c) }, func(i uint64, e *packEntry) error {'''
n='''	var observedCRC uint32
	footerSHA, err := scanPackLayoutCRC(f, st.Size(), nil, func(c uint64) { seen.reset(c) }, func(i uint64, e *packEntry) error {'''
assert f.count(o)==1
f=f.replace(o,n)
o='''		n++
		return nil
	})'''
assert f.count(o)==1
f=f.replace(o,'''		n++
		return nil
	}, &observedCRC)''')
p=f.index('\tindexCRC := uint32(0)')
q=f.index('\tfooterOff :=',p)
original=f[p:q].replace('indexCRC := uint32(0)','indexCRC = 0')
f=f[:p]+'''	indexCRC:=observedCRC
	// Every row matched the expected canonical encoding and its CRC.
	// Only the diagnostic stock arm rebuilds that same CRC a second time.
	if !ma2816ReuseCRC {
'''+original+'''	}
'''+f[q:]
f+='\n\nvar ma2816ReuseCRC=os.Getenv("MA2816_CRC")=="observed"\n'
Path(dst).write_text(s[:a]+f+s[b:])
