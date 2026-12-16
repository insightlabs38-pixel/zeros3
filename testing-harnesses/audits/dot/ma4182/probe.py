from pathlib import Path
import re
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('4168','4182').replace('ZEROS3_MA4182_DIR','ZEROS3_MA4168_DIR')
s=s.replace('"runtime"','').replace('"sync/atomic"','').replace('"time"','')
s=re.sub(r"(?m)^.*(var ma4182Mode atomic.Int32|ma4182Mode.Store\().*\n","",s)
s=s.replace('for mode := range int32(3) {','for mode := range int32(1) {')
i=s.index('rounds := 6')
j=s.index('t.Logf("MA4182 exact:',i)
s=s[:i]+'''for _,q:=range queries{
    if q[1]==0{continue}
    o,n:=int(q[0]),int(q[1])
    if !bytes.Equal(signed(key,o,n),data[o:o+n]){t.Fatal("signed range differs",q)}
}
if !bytes.Equal(signed(key,0,0),data){t.Fatal("whole catalog path differs")}
counts:=map[string]int{"bert":326,"llama":127,"t5":110}
if len(trace)!=counts[name]{t.Fatal("changed expected native component geometry",name,len(trace))}
''' +s[j:]
b.write_text(s)
