from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3816","ma3846").replace("MA3816","MA3846")
s=s.replace("var ma3846Mode int\n","").replace("\tdefer func() { ma3846Mode = 0 }()\n","")
s=s.replace("for i := range 3 {\n\t\t\t\t\t\tmode := (j + i) % 3\n\t\t\t\t\t\tma3846Mode = mode", "for _,mode:=range []int{1} {")
s=s.replace("\t\t\tma3846Mode = 1\n","").replace("rounds := 5","rounds := 1")
assert "ma3846Mode" not in s
b.write_text(s)
