import pathlib,sys,re
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func (s *Store) planTierMove(');b=s.index('// movePack',a);f=s[a:b].replace('planTierMove(','planTierMoveIndex3695(',1)
a=f.index('find := func(');b=f.index('\n\tvar items',a)
f=f[:a]+'''type key struct{tier tier;id string}
 by:=make(map[key]*packInfo,len(st.packs))
 for i:=range st.packs{p:=&st.packs[i];k:=key{p.tier,p.id};if by[k]==nil{by[k]=p}}
 find:=func(t tier,id string)*packInfo{return by[key{t,id}]}'''+f[b:]
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("errors";"sort";"slices";"fmt";"os";"path/filepath")\n'+f)
