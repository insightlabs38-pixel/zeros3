"""Reuse exact native checks with row-preserving, size-eligible model histories."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("4076","4106").replace("LR970","MA4106")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put('type row struct{File,Family,Role,Dtype,Sha256 string;Count,Step int}',
    'type row struct{File,Family,Role,Dtype,Sha256 string;Count,Step int;Shape []int}')
put('len(b)!=r.Count||len(b)!=256<<10||hex.EncodeToString(sum[:])!=r.Sha256',
    'len(b)!=r.Count||len(b)==0||len(b)>512<<10||hex.EncodeToString(sum[:])!=r.Sha256')
put('mp[r.Role]=map[string]any{"dtype":r.Dtype,"shape":[]int{len(b)/w},"data_offsets":[]int{len(data),len(data)+len(b)}}',
    '''if len(r.Shape)!=2||r.Shape[0]<=0||r.Shape[1]<=0||int64(r.Shape[0])*int64(r.Shape[1])*int64(w)!=int64(len(b)){
                       t.Fatal("incorrect native row shape",r.Shape,r.File)
                    }
                    mp[r.Role]=map[string]any{"dtype":r.Dtype,"shape":r.Shape,"data_offsets":[]int{len(data),len(data)+len(b)}}''')
put('versions=append(versions,append(frame,data...))',
    '''if headerLen+len(data)<zn7MinObject{t.Fatalf("below ZN7 minimum: %d",headerLen+len(data))}
                versions=append(versions,append(frame,data...))''')
put('opts:=0\n\t\t\t\t\tif rep.ZN7!=nil{opts=rep.ZN7.Options}',
    '''opts,declined:=0,0
                    if rep.ZN7!=nil{opts,declined=rep.ZN7.Options,rep.ZN7.Failed}
                    t.Logf("MA4106 ZN7 admission family=%s mode=%s qualifying_size=%d offered=%d failed=%d priced_bytes=%d",family,mode,len(versions[0]),opts,declined,rep.Planned.Bytes)''')
Path(sys.argv[2]).write_text(s)
