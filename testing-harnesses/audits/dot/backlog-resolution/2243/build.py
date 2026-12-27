from pathlib import Path
d=Path(__file__).parent
s=Path('/tmp/zs-base227/zeros3.go').read_text()
a=s.index('type consumeState struct');b=s.index('// ---- the consumer ----',a)
p=s[a:b].replace('consumeState','splitConsume2243').replace('newConsumeState','newSplitConsume2243')
# Renaming lower-case type replacement does not alter the existing new name.
p=p.replace('loaded []bool','loaded []bool\n idsLoaded []bool\n loadPart func(int,bool)([]byte,error)')
p=p.replace('s.keys = p.Counts.Keys','s.idsLoaded=make([]bool,p.Shards)\n s.keys = p.Counts.Keys')
a=p.index('func (s *splitConsume2243) get(i int) error');b=p.index('// consumeValue',a)
get='''func (s *splitConsume2243) get(i int) error {
 if err:=s.getState(i);err!=nil{return err}
 return s.getIDs(i)
}
func (s *splitConsume2243) getState(i int) error {
 if s.loaded[i]{return nil}
 var b []byte;var err error
 if s.loadPart!=nil{b,err=s.loadPart(i,false)}else if s.load!=nil{b,_,err=s.load(i)}
 if err!=nil{return err}
 ents:=map[string]*consumeEntry{}
 for n,line:=range bytes.Split(b,[]byte("\\n")){
  if len(line)==0{continue}
  e:=&consumeEntry{};if err:=json.Unmarshal(line,e);err!=nil{return fmt.Errorf("consume: shard %02x, line %d: %w",i,n+1,err)}
  ents[e.K]=e
 }
 s.shards[i],s.size[i],s.loaded[i]=ents,int64(len(b)),true
 return nil
}
func (s *splitConsume2243) getIDs(i int)error{
 if s.idsLoaded[i]{return nil}
 var b []byte;var err error
 if s.loadPart!=nil{b,err=s.loadPart(i,true)}else if s.load!=nil{_,b,err=s.load(i)}
 if err!=nil{return err}
 ids:=map[string]bool{};var order []string
 for _,id:=range strings.Split(string(b),"\\n"){if id!=""{ids[id]=true;order=append(order,id)}}
 s.ids[i],s.order[i],s.added[i],s.idsLoaded[i]=ids,order,len(order),true
 return nil
}
'''
p=p[:a]+get+p[b:]
# Existing consumeValue function is shared unchanged; remove copied declaration.
a=p.index('// consumeValue');b=p.index('// apply takes',a);p=p[:a]+p[b:]
p=p.replace('if err := s.get(i); err != nil {\n\t\t\t\treturn err','if err := s.getIDs(i); err != nil {\n\t\t\t\treturn err',1)
p=p.replace('if err := s.get(i); err != nil {\n\t\treturn err','if err := s.getState(i); err != nil {\n\t\treturn err',1)
p=p.replace('''\t\tif err := s.get(i); err != nil {
\t\t\treturn nil, nil, err
\t\t}
\t\tif every || s.dirty[i] {''','''        if every || s.dirty[i] {
           if err:=s.getState(i);err!=nil{return nil,nil,err}''')
p=p.replace('from := s.added[i]','if err:=s.getIDs(i);err!=nil{return nil,nil,err}\nfrom := s.added[i]')
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/json";"errors";"fmt";"maps";"slices";"strings")\n'+p)
