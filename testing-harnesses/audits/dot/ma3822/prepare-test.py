from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3794","ma3822").replace("MA3794","MA3822")
s=s.replace("var ma3822Split bool\n","").replace("\tdefer func() { ma3822Split = false }()\n","").replace("ma3822Split = a == 1","")
s=s.replace("rounds := 5","rounds := 1").replace("arms := []int{0, 1, 2}","arms := []int{0, 1}").replace("arms = []int{2, 1, 0}","arms = []int{1, 0}")
assert "ma3822Split" not in s
b.write_text(s)
