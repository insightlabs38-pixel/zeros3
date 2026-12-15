from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3804","ma3832").replace("MA3804","MA3832").replace("GitReplayCopies","GitSinglePiece")
s=s.replace("var ma3832Mode int\n","").replace("\tdefer func() { ma3832Mode = 0 }()\n","")
s=s.replace("for mode := range 4 {\n\t\t\t\tma3832Mode = mode","for _, mode := range []int{1} {")
s=s.replace("for i := range 4 {\n\t\t\t\t\tmode := (i + j) % 4\n\t\t\t\t\tma3832Mode = mode","for _, mode := range []int{1} {")
s=s.replace("\t\tma3832Mode = 0\n","").replace("rounds := 5","rounds := 1").replace("all four arms","clean path")
assert "ma3832Mode" not in s
s=s.replace('"crypto/sha256"','"crypto/sha256"\n "encoding/binary"')
extra=c.read_text()
b.write_text(s+"\n"+extra)
