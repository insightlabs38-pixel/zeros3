from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
assert s.count("ma3236Data(t, s, 270)")==1
i=s.index("import ("); j=s.index(")",i)
s=s[:j]+'\n    "strconv"'+s[j:]
s=s.replace("TestMA3242CLISeed","TestMA3252CLISeed").replace("MA3242_FIXTURE","MA3252_FIXTURE")
s=s.replace("ma3236Data(t, s, 270)",'''n, e := strconv.Atoi(os.Getenv("MA3252_ROWS"))
    mustOK(t,e)
    if n < 1 || n > 12000 { t.Fatal("fixture row bound",n) }
    ma3236Data(t,s,n)''').replace("MA3242 persisted CLI comparison fixture","MA3252 persisted CLI comparison fixture")
assert s.count('fmt.Sprintf("common content %d", i%23)')==1
k='body := []byte(fmt.Sprintf("common content %d", i%23))'
assert s.count(k)==1
s=s.replace(k,k+"""
        if os.Getenv("MA3252_UNIQUE")=="1" {body=[]byte(fmt.Sprintf("unique content %08d",i))}
""")
b.write_text(s)
