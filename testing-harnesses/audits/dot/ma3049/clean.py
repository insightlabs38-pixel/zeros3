from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
def sub(x,y):
 global s
 assert s.count(x)==1,x
 s=s.replace(x,y)
sub("var ma3042SameHandle bool\n\n","")
x=s.count("ma3042ReadFrame(");assert x==2
s=s.replace("ma3042ReadFrame(", "readBoundedFileStat(")
sub("""func readBoundedFileStat(path string, limit int64) ([]byte, os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}""","""func readBoundedFileStat(path string, limit int64) ([]byte, os.FileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		// Preserve the former pathname stat error when both operations fail.
		// Only the failed-open path does the extra lookup.
		if _, statErr := os.Stat(path); statErr != nil {
			return nil, nil, statErr
		}
		return nil, nil, err
	}""")

i=s.index("\tvar fi os.FileInfo\n\tvar data []byte\n\tvar err error\n\tconst limit = maxSnapshotPayload")
j=s.index("\n\tif err != nil {",i)
s=s[:i]+"\tdata, fi, err := readBoundedFileStat(path, maxSnapshotPayload+snapshotHeaderSize+4)"+s[j:]
b.write_text(s)
t=c.read_text().replace("func TestMA3042SameOpenFile","func TestMA3049SameOpenFile").replace('ma3042ReadFrame(', 'readBoundedFileStat(')
i=t.index("func TestMA3042ReadCost(")
t=t[:i]
t=t.replace('ma3042SameHandle = true\n\tdefer func() { ma3042SameHandle = false }()\n\t','')
t=t.replace("TestMA3042Signed","TestMA3049Signed").replace("MA3042 exact","MA3049 exact")
t=t.replace('\n\t"fmt"','').replace('\n\t"time"','')
t+="""
func TestMA3049LegacyErrors(t *testing.T) {
 root:=t.TempDir()
 missing:=filepath.Join(root,"missing.snap")
 loop:=filepath.Join(root,"loop.snap")
 if e:=os.Symlink(loop,loop);e!=nil{t.Fatal(e)}
 for _,p:=range []string{root,missing,loop}{
  _,a:=os.Stat(p)
  if a==nil{ _,a=readBoundedFile(p,32)}
  _,_,b:=readBoundedFileStat(p,32)
  if a==nil || b==nil || a.Error()!=b.Error(){t.Fatalf("%q: old=%v new=%v",p,a,b)}
 }
 t.Log("MA3049 exact legacy path errors=3")
}
"""
assert "ma3042" not in t
c.write_text(t)
