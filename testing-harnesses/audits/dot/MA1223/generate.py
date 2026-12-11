from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1195/src/zeros3.go').read_text()
a=s.index('func (s *Store) remoteRecall(')
b=s.index('\n// RemoteCollectReport',a)
f=s[a:b]
a1='rep := RemoteRecallReport{DryRun: !apply}'
assert f.count(a1)==1
f=f.replace(a1,a1+'''
 var workspace moveVerifyWorkspace
 var proof *moveVerifyWorkspace
 if ma1223Reuse.Load(){proof=&workspace}''',1)
assert f.count('verifyPackFile(out.Name())')==1
f=f.replace('verifyPackFile(out.Name())','verifyPackFileSeedWork(out.Name(),nil,nil,false,proof)',1)
(p/'src/zeros3.go').write_text(s[:a]+f+s[b:])
