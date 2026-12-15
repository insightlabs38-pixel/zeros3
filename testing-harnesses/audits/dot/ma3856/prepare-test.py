from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3826","ma3856").replace("MA3826","MA3856")
s=s.replace("var ma3856Mode int\n","").replace("\tdefer func() { ma3856Mode = 0 }()\n","")
s=s.replace("for mode := range 4 {\n\t\t\t\tma3856Mode = mode","for range 1 {")
s=s.replace("for i := range 4 {\n\t\t\t\t\tmode := (i + r) % 4\n\t\t\t\t\tma3856Mode = mode","for _, mode := range []int{3} {")
s=s.replace("rounds := 7","rounds := 1")
assert "ma3856Mode" not in s
s=s.replace("\"bytes\"","\"bytes\"\n \"context\"")
b.write_text(s+"\n"+c.read_text().replace("MA3838","MA3856").replace("ma3838","ma3856"))
