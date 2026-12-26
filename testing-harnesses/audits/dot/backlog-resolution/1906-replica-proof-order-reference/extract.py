import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('type ReplicaProof struct');b=s.index('const replicaRecordFormat',a);c=s.index('func (r *replicaRecord) add(');z=s.index('// newest returns',c);stock=s[a:b]+s[c:z];(d/'stock.go').write_text('package main\nimport("cmp";"slices";"time")\n'+stock)
