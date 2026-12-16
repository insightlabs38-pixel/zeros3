from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4202","MA4204").replace("ZEROS3_MA4162_DIR","ZEROS3_MA4204_DIR")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('[]int32{0, -8, -24, -32, -40, -48}','[]int32{0,-8,-32,-64}')
put('if footerLen < 32<<10 {','if footerLen <= 64<<10 {')
put('if width == -32 || width == -40 || width == -48 {','if width == -32 || width == -40 || width == -48 || width == -64 {')
put('''if width != -32 {
							stride = 8 << 10
						}''','''if width==-64{stride=64<<10}else if width!=-32{stride=8<<10}''')
b.write_text(s)
