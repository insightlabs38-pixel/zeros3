from pathlib import Path
d=Path(__file__).parent
s=Path('/tmp/zs-base227/zeros3.go').read_text()
a=s.index('type consumeState struct');b=s.index('// ---- the consumer ----',a)
orig=s[a:b]
# Exact old model oracle with distinct type and constructor; existing consumeValue is shared.
stock=orig.replace('consumeState','stockConsume2249').replace('newConsumeState','newStockConsume2249')
x=stock.index('// consumeValue');y=stock.index('// apply takes',x);stock=stock[:x]+stock[y:]
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/json";"errors";"fmt";"maps";"slices";"strings")\n'+stock)
p=orig.replace('loaded []bool','loaded []bool\n idsLoaded []bool\n loadPart func(int,bool)([]byte,error)')
p=p.replace('s.keys = p.Counts.Keys','s.idsLoaded=make([]bool,p.Shards)\n s.keys = p.Counts.Keys')
x=p.index('func (s *consumeState) get(i int) error');y=p.index('// consumeValue',x)
new='''func consumeEntriesPart(i int,b []byte)(map[string]*consumeEntry,error){
 ents:=map[string]*consumeEntry{}
 for n,line:=range bytes.Split(b,[]byte("\\n")){
  if len(line)==0{continue}
  e:=&consumeEntry{};if err:=json.Unmarshal(line,e);err!=nil{return nil,fmt.Errorf("consume: shard %02x, line %d: %w",i,n+1,err)}
  ents[e.K]=e
 }
 return ents,nil
}
func consumeIDsPart(b []byte)(map[string]bool,[]string){
 ids:=map[string]bool{};var order []string
 for _,id:=range strings.Split(string(b),"\\n"){if id!=""{ids[id]=true;order=append(order,id)}}
 return ids,order
}
// get remains the complete shard load for callers that require both halves,
// including the existing combined loader. Never mark failed reads as loaded.
func(s *consumeState)get(i int)error{
 if s.loadPart!=nil{if err:=s.getState(i);err!=nil{return err};return s.getIDs(i)}
 if s.loaded[i]&&s.idsLoaded[i]{return nil}
 var ents,ids []byte;var err error
 if s.load!=nil{ents,ids,err=s.load(i);if err!=nil{return err}}
 var m map[string]*consumeEntry
 if !s.loaded[i]{m,err=consumeEntriesPart(i,ents);if err!=nil{return err}}
 if !s.loaded[i]{s.shards[i],s.size[i],s.loaded[i]=m,int64(len(ents)),true}
 if !s.idsLoaded[i]{idsMap,order:=consumeIDsPart(ids);s.ids[i],s.order[i],s.added[i],s.idsLoaded[i]=idsMap,order,len(order),true}
 return nil
}
func(s *consumeState)getState(i int)error{
 if s.loaded[i]{return nil}
 if s.loadPart==nil{return s.get(i)}
 b,err:=s.loadPart(i,false);if err!=nil{return err}
 m,err:=consumeEntriesPart(i,b);if err!=nil{return err}
 s.shards[i],s.size[i],s.loaded[i]=m,int64(len(b)),true
 return nil
}
func(s *consumeState)getIDs(i int)error{
 if s.idsLoaded[i]{return nil}
 if s.loadPart==nil{return s.get(i)}
 b,err:=s.loadPart(i,true);if err!=nil{return err}
 m,order:=consumeIDsPart(b);s.ids[i],s.order[i],s.added[i],s.idsLoaded[i]=m,order,len(order),true
 return nil
}
'''
p=p[:x]+new+p[y:]
p=p.replace('if err := s.get(i); err != nil {\n\t\t\t\treturn err','if err := s.getIDs(i); err != nil {\n\t\t\t\treturn err',1)
p=p.replace('if err := s.get(i); err != nil {\n\t\treturn err','if err := s.getState(i); err != nil {\n\t\treturn err',1)
p=p.replace('''\t\tif err := s.get(i); err != nil {
\t\t\treturn nil, nil, err
\t\t}
\t\tif every || s.dirty[i] {''','''        if every || s.dirty[i] {
           if err:=s.getState(i);err!=nil{return nil,nil,err}''')
p=p.replace('from := s.added[i]','if err:=s.getIDs(i);err!=nil{return nil,nil,err}\nfrom := s.added[i]')
s=s[:a]+p+s[b:]
# Existing combined API retained. Native head's separate parts use current pinned generation.
a=s.index('func (h *consumeHead) shard(i int)')
s=s[:a]+'''func (h *consumeHead) shardPart(i int,ids bool)([]byte,error){
 if ids{return h.file(fmt.Sprintf("ids/%02x.txt",i))}
 return h.file(fmt.Sprintf("state/%02x.jsonl",i))
}

'''+s[a:]
# Actual stream and feed use independent parts when reopening existing state.
for name in ['func Consume(', 'func consumeFeed(']:
 a=s.index(name);b=s.index('\nfunc ',a+1);p=s[a:b]
 marker='st, err := newConsumeState(p, load)\n\tif err != nil {\n\t\treturn res, err\n\t}'
 assert marker in p,name
 p=p.replace(marker,marker+'\nif head!=nil{st.loadPart=head.shardPart}',1)
 s=s[:a]+p+s[b:]
a=s.index('func checkFeedConsumer(');b=s.index('\nfunc ',a+1);p=s[a:b]
marker='st, err := newConsumeState(h.p, h.shard)\n\tif err != nil {\n\t\treturn err\n\t}'
assert marker in p
p=p.replace(marker,marker+'\nst.loadPart=h.shardPart').replace('s.get(i)','s.getState(i)')
s=s[:a]+p+s[b:]
# The show command needs only state for one queried key.
a=s.index('st, err := newConsumeState(h.p, h.shard)',s.index('case "show":',s.index('func runConsume(')))
b=s.index('\n\t}\n}',a)
p=s[a:b].replace('fail(err)\n\t\tlines','fail(err)\n st.loadPart=h.shardPart\n\t\tlines').replace('fail(st.get(i))','fail(st.getState(i))')
s=s[:a]+p+s[b:]
(d/'modified.go').write_text(s)
