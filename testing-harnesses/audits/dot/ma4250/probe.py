from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4234","MA4250")
for library in ("bytes","fmt","io"):
    s=s.replace('\n\t"'+library+'"',"")
s=s.replace("containers := map[int]string{}","")
i=s.index("func TestMA4250Warm(")
j=s.index("func ma4172RealHistory",i)
s=s[:i]+s[j:]
i=s.index("last := len(versions) - 1")
j=s.index("containers := zn7Containers",i)
s=s[:i]+'''if warm || len(old)!=2 { t.Fatal("wrong fixture control",family,mode) }
    m,err:=l.s.readVerifiedManifest(old[1].manifestUUID,old[1].manifestSHA256)
    mustOK(t,err)
    if m.ObjectSHA256!=ma4172DigestHex(versions[1]){t.Fatal("wrong archival body")}
    ma4250Budgets(t,l,key,family,mode,m,versions[1],versions[2])
    opts:=0
    if rep.ZN7!=nil {opts=rep.ZN7.Options}
    '''+s[j:]
needle='[]string{"stock", "layout", "base-layout"}'
assert s.count(needle)==1
b.write_text(s.replace(needle,'[]string{"stock","base-layout"}'))
