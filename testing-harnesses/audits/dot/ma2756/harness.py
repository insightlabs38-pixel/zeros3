from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2744','MA2756').replace('ma2744','ma2756')
x='z := 1 + (i*11)%64'
assert s.count(x)==1
s=s.replace(x,x+'\n\t\tif g==2 { z=1 }')
x='case 1:\n\t\tn = 2304\n\t\tb9Grouped(t, 256<<10)'
assert s.count(x)==1
s=s.replace(x,x+'\n\tcase 2:\n\t\tn = 10000\n\t\tb9Grouped(t,256<<10)')
Path(sys.argv[2]).write_text(s)
