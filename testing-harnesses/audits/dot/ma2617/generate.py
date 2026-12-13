from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func buildSyncPlan(');b=s.index('// negotiateSyncMissing runs',a)
p=s[a:b]
old='''	seen := make(map[string]bool, len(chunks))
	for _, c := range chunks {
		if seen[c.SHA256] {
			continue
		}
		seen[c.SHA256] = true'''
assert p.count(old)==1
new=p.replace(old,'''	for _, c := range chunks {
		if _, seen := plan.offsetBySHA[c.SHA256]; seen {
			continue
		}''')
if sys.argv[3]=='native':
 out=s[:a]+new+s[b:]
else:
 specs=[]
 for name in ['syncChunkDescriptor','syncLocalChunk','syncPlan']:
  i=s.index('type '+name+' struct {')
  j=s.index('\n}',i)+2
  specs.append(s[i:j])
 out='package main\n'+'\n'.join(specs)+'\n'+p+new.replace('buildSyncPlan','collapsedPlan')+new.replace('buildSyncPlan','smallHintPlan').replace('len(chunks)),','min(len(chunks),256)),')
Path(sys.argv[2]).write_text(out)
