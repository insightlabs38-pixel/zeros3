from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("4058","4122").replace("ma4122Window","ma4122RecordBytes").replace("ActiveModelWindowWidth","ActiveModelRecordWidth")
def put(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
put('recipe.Ops[0].E != width/2','recipe.Ops[0].E!=repModelWindow/2')
put('tensorCount++','''if width!=repModelWindow{
                            mem:=ch.Rep.Members[recipe.Ops[0].Res]
                            d:=rs.desc(mem.SHA)
                            if d==nil||d.Size!=mem.Size||len(d.Refs)<2{t.Fatal("fixed component geometry absent")}
                            for ix,ref:=range d.Refs{
                                if ref.Len>uint32(width)||ix<len(d.Refs)-1&&ref.Len!=uint32(width){
                                    t.Fatal("wrong stored component record geometry",ix,ref.Len,width)
                                }
                            }
                        }
                        tensorCount++''')
put('mode := fmt.Sprintf("model-%d", width)','mode := fmt.Sprintf("record-%d", width)')
put('MA4122 width family=','MA4122 records family=')
put('MA4122 ranges family=%s window=','MA4122 ranges family=%s record=')
Path(sys.argv[2]).write_text(s)
