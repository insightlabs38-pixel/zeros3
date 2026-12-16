from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4142","MA4162").replace("ZEROS3_MA4110_DIR","ZEROS3_MA4162_DIR")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put("Size         int", "Size,Columns int")
put("for _, schema := range []int{len(rec.Cols), 768} {",
    '''if len(rec.Cols)!=f.Columns{t.Fatalf("actual leaf width %d != %d",len(rec.Cols),f.Columns)}
    for _,schema:=range []int{len(rec.Cols)}{''')
put('''				for len(rr.Cols) < schema {
					rr.Cols = append(rr.Cols, rec.Cols[0])
				}
''','')
put('''					if q.scope == "whole" {
						repeats = 1
					}''','''                    if q.scope=="whole"{rounds,repeats=1,1}''')
put('"MA4162 exact: real parse and native byte replay, modeled wide unused-column state"',
    '"MA4162 exact: native wide writer footer, typed page and whole bytes"')
b.write_text(s)
