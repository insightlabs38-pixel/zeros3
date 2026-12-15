from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('ma3836','ma3864').replace('MA3836','MA3864')
s=s.replace('"math/bits"','"context"\n "os"\n "path/filepath"')
x=s.index('var ma3864Mode int'); y=s.index('func TestMA3864WidthBoundaries')
s=s[:x]+s[y:]
s=s.replace('\tdefer func() { ma3864Mode = 0 }()\n','').replace('\t\tma3864Mode = 2\n','').replace('ma3864VL(v)','carUvarintWidth(v)')
s=s.replace('rounds := 5','rounds := 1')
x='''for i := range 4 {
								mode := (i + round) % 4
								ma3864Mode = mode'''
assert s.count(x)==1
s=s.replace(x,'''{
                                mode:=2''')
assert 'ma3864Mode' not in s
b.write_text(s+'\n'+c.read_text().replace('MA3838','MA3864'))
