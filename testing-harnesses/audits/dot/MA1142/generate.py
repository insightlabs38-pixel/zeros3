from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df67/src/zeros3.go').read_text()
a=s.index('func (s *Store) repOpenReader(');b=s.index('\n}',a)+2
f=s[a:b]
k='root, err = s.loadRepRoot(man.ManifestUUID)'
assert f.count(k)==1
f=f.replace(k,'''ma1142Loads.Add(1)
        running:=ma1142Running.Add(1)
        for old:=ma1142Peak.Load();running>old;old=ma1142Peak.Load(){
          if ma1142Peak.CompareAndSwap(old,running){break}
        }
        root,err=s.loadRepRoot(man.ManifestUUID)
        ma1142Running.Add(-1)''',1)
(p/'src/zeros3.go').write_text(s[:a]+f+s[b:])
