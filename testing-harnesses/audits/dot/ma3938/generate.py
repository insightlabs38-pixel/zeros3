from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func verifyMetadataArchive(')
j=s.index('func (s *Store) verifyMetadataPages(',i)
fn=s[i:j]
x='''var head [4]byte
	frame := make([]byte, metaPageLimit)'''
y='''var head [4]byte
    frame := make([]byte, metaPageLimit)
    rr:=ma3938Reader{f}
    var scan *bufio.Reader
    if ma3938Mode & 2 != 0 {
      begin:=int64(len(magic))
      scan=bufio.NewReaderSize(io.NewSectionReader(rr,begin,limit-begin),32<<10)
    }
    readScan:=func(p []byte,off int64)(int,error){
      if scan!=nil{return io.ReadFull(scan,p)}
      return rr.ReadAt(p,off)
    }'''
assert fn.count(x)==1
fn=fn.replace(x,y).replace('f.ReadAt(head[:], at)','readScan(head[:], at)').replace('f.ReadAt(frame[:size], at)','readScan(frame[:size], at)')
x='''body := make([]byte, p.size)
		_, err := f.ReadAt(body, p.at)'''
y='''var body []byte
        if ma3938Mode & 1 != 0 {body=frame[:p.size]} else {body=make([]byte,p.size)}
        _, err := f.ReadAt(body, p.at)'''
assert fn.count(x)==1
fn=fn.replace(x,y)
b.write_text(s[:i]+fn+s[j:])
