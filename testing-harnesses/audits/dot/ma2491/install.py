from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
probe=Path("ma2489/wire_test.go").read_text()
i=probe.index("const rowStart");j=probe.index("func ma2489Marshal(",i);k=probe.index("func ma2489Input(",j)
constants=probe[i:j].strip()
fn=probe[j:k].replace("func ma2489Marshal(","func marshalSyncCommitRows(",1)
x=fn.index("{")+1;fn=fn[:x]+"\n"+constants+"\n"+fn[x:]
a=s.index("func commitSyncObject(");b=s.index("\n// syncStats ",a)
f=s[a:b]
old="reqBody, err := json.Marshal(syncCommitRequest{"
assert f.count(old)==1 and 'func marshalSyncCommitRows' not in s
f=f.replace(old,"reqBody, err := marshalSyncCommitRows(syncCommitRequest{")
p.write_text(s[:a]+fn+"\n"+f+s[b:])
