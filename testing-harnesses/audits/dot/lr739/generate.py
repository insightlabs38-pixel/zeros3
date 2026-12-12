from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def struct(name):
 a=s.index(f'type {name} struct {{')
 return s[a:s.index('\n}',a)+3]
a=s.index('func buildSyncPlan(');b=s.index('\n}',a)+3
c=s.index('func commitSyncObject(')
x=s.index('\tchunks := make(',c);y=s.index('\tcontentType :=',x)
Path(sys.argv[2]).write_text('package main\n\n'+struct('syncChunkDescriptor')+struct('syncLocalChunk')+struct('syncPlan')+s[a:b]+
       '\nfunc stockCommitRows(plan syncPlan) []syncChunkDescriptor {\n'+s[x:y]+'\treturn chunks\n}\n')
