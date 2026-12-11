from pathlib import Path
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
s=q.read_text()
parent=(p.parent/'ma1195/src/zeros3.go').read_text()
a='func verifyPackFileSeed('
b='func verifyPackExact('
x,y=s.index(a),s.index(b)
s=s[:x]+parent[parent.index(a):parent.index(b)]+s[y:]
x=s.index('func (s *Store) remoteRecall(')
y=s.index('\n// RemoteCollectReport',x)
f=s[x:y]
a='rep := RemoteRecallReport{DryRun: !apply}'
assert f.count(a)==1
f=f.replace(a,a+'\n\tvar proof moveVerifyWorkspace',1)
assert f.count('verifyPackFile(out.Name())')==1
f=f.replace('verifyPackFile(out.Name())','verifyPackFileSeedWork(out.Name(),nil,nil,false,&proof)',1)
q.write_text(s[:x]+f+s[y:])
