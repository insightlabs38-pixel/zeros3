from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func buildSyncPlan(')
b=s.index('// negotiateSyncMissing',a)
body=s[a:b]
assert body.count('seen := make(map[string]bool, len(chunks))')==1
assert body.count('if seen[c.SHA256] {')==1
assert body.count('seen[c.SHA256] = true')==1
new=body.replace('\tseen := make(map[string]bool, len(chunks))\n','').replace('if seen[c.SHA256] {','if _, present := plan.offsetBySHA[c.SHA256]; present {').replace('\t\tseen[c.SHA256] = true\n','')
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
