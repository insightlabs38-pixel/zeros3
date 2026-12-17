from pathlib import Path
import sys

base,out,donor=map(Path,sys.argv[1:])
s=base.read_text()
d=donor.read_text()
def once(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
def between(text,begin,end):
 i=text.index(begin)
 return text[i:text.index(end,i)]
old=between(s,'func backupPathOK(', '// backupPathLess')
new=between(d,'func path4656(', 'func line4656(').replace('path4656','backupPathOK',1)
once(old,new)
start=s.index('func backupPathCompare(')
old=s[start:s.index('\n}\n',start)+3]
new=between(d,'func compare4656(', 'func TestMA4656ExactPathOrder').replace('compare4656','backupPathCompare',1)
once(old,new)
a='func captureStore(src, dst string, inv io.Writer, managed []byte, base *backupBase) (captureStats, error) {\n\tvar st captureStats'
b='''func emitBackupInventoryLine(w io.Writer, scratch *[]byte, directory bool, digest []byte, size int64, name string) error {
	buf:=(*scratch)[:0]
	if directory {
		buf=append(buf,"dir 0 "...)
	} else {
		buf=hex.AppendEncode(buf,digest)
		buf=append(buf,' ')
		buf=strconv.AppendInt(buf,size,10)
		buf=append(buf,' ')
	}
	buf=append(buf,name...)
	buf=append(buf,'\\n')
	*scratch=buf
	_,err:=w.Write(buf)
	return err
}

'''+a+'\n\tvar inventoryScratch []byte'
once(a,b)
once('if _, err := fmt.Fprintf(inv, "dir 0 %s\\n", r); err != nil {',
     'if err := emitBackupInventoryLine(inv,&inventoryScratch,true,nil,0,r); err != nil {')
once('if _, err := fmt.Fprintf(inv, "%x %d %s\\n", h.Sum(nil), size, r); err != nil {',
     'var digest [sha256.Size]byte\n\t\t\t\tif err := emitBackupInventoryLine(inv,&inventoryScratch,false,h.Sum(digest[:0]),size,r); err != nil {')
out.write_text(s)
