from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="""func nsCmpBS(b []byte, s string) int {
	n := min(len(b), len(s))
	for i := 0; i < n; i++ {"""
assert s.count(a)==1
q="""var ma722WordCompare bool

func nsCmpBS(b []byte, s string) int {
 n := min(len(b),len(s))
 i:=0
 if ma722WordCompare && n>=24 && b[0]==s[0] {
  for ;i+8<=n;i+=8{
   x:=binary.BigEndian.Uint64(b[i:])
   y:=binary.BigEndian.Uint64([]byte(s[i:i+8]))
   if x<y {return -1}
   if x>y {return 1}
  }
 }
 for ;i<n;i++ {"""
Path(sys.argv[2]).write_text(s.replace(a,q))
