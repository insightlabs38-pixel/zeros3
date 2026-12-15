from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('ma3858Mode','ma3882Mode').replace('MA3858','MA3882')
s=s.replace('"bytes"','"bytes"\n "encoding/binary"').replace('for a := range 3 {','for a := range 4 {').replace('[3]int{0, 3, 4}[(a+i)%3]','[4]int{0,3,4,5}[(a+i)%4]')
b.write_text(s+'\n'+c.read_text())
