from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4222","MA4230")
def put(x,y):
    global s
    assert s.count(x)==1,(x,s.count(x))
    s=s.replace(x,y)
put('[]int32{0, -8, -64, -80}','[]int32{0,-8,-64,-80}')
put('defer ma4176FooterWidth.Store(0)', '''defer ma4176FooterWidth.Store(0)
    oldTrace:=ma4230Trace(t,"ZEROS3_MA4230_OLD")
    newTrace:=ma4230Trace(t,"ZEROS3_MA4230_NEW")''')
i=s.index('before := l.s.rep.rangeReads.Load()')
j=s.index('regular, blocks, files := ma4118Footprint(t, d)',i)
s=s[:i]+'''
     if pageOff < 0 {t.Fatal("invalid typed range offset")}
     ma4230Paired(t,l,f.File,raw,width,signed,oldTrace,newTrace)
     if !bytes.Equal(signed(f.File,0,0),raw){t.Fatal("whole data mismatch")}
'''+s[j:]
b.write_text(s)
