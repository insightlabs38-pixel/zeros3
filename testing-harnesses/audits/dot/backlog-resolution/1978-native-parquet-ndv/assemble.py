from pathlib import Path
import re
d=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/1974/theta-core.txt').read_text()+Path('/tmp/zs-resume/studies/1974/implementation.txt').read_text()
s=s.replace('1974','Native')
s=s.replace('field,kind string,k int,direct bool','field,kind string,id int64,k int')
s=s.replace('col:=-1\n for i,c:=range f.Columns','if id>=0{var e error;field,e=ndvNativeFieldByID(f,id);if e!=nil{return nil,m,e}}\n col:=-1\n for i,c:=range f.Columns')
s=s.replace('case "int":if c.Phys!=repPQTInt32','case "string":if c.Phys!=repPQTByteArr||!(c.Logical=="STRING"||c.Converted==0){return nil,m,fmt.Errorf("string type mismatch")};case "long":if c.Phys!=repPQTInt64||c.Logical!=""||c.Converted!=-1{return nil,m,fmt.Errorf("long type mismatch")};case "int":if c.Phys!=repPQTInt32')
s=s.replace('if direct{seen=make([]bool,v.n);empties=make([]bool,v.n)}','seen=make([]bool,v.n);empties=make([]bool,v.n)')
s=s.replace('if direct&&repPQdictEnc(p.Enc)','if repPQdictEnc(p.Enc)')
s=s.replace('return v[4:],nil','if kind=="string"&&!utf8.Valid(v[4:]){return nil,fmt.Errorf("invalid UTF-8 string")};return v[4:],nil')
s=s.replace('switch kind{case "binary"','fixedWidth:=0;if q,ok:=strings.CutPrefix(kind,"fixed:");ok{fixedWidth,_=strconv.Atoi(q);kind="fixed"};switch kind{case "binary"').replace('c.TypeLen<1','c.TypeLen!=fixedWidth||fixedWidth<1')
(d/'generated-core.txt').write_text(s)
