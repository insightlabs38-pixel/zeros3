from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1181/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
signature='func verifyPackFileSeed(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool) (packInfo, []packEntry, error)'
one(signature+' {',signature+'''{
 return verifyPackFileSeedWork(path,accept,damaged,seed,nil)
}
type ma1190Scratch struct{payload,decoded []byte; reader *bufio.Reader; shareReader bool}
func verifyPackFileSeedWork(path string,accept func(packEntry,[]byte,[]byte)bool,damaged func(string,int,packEntry,error),seed bool,work *ma1190Scratch)(packInfo,[]packEntry,error){''')
one('r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), scanBufSize(info.size, 1<<20))','''input:=io.TeeReader(io.LimitReader(f,info.size-packFooterSize),body)
 target:=scanBufSize(info.size,1<<20)
 var r *bufio.Reader
 if work!=nil&&work.shareReader{
  if work.reader==nil||work.reader.Size()<target{
    work.reader=bufio.NewReaderSize(input,target)
  }else{work.reader.Reset(input)}
  r=work.reader
  defer r.Reset(nil)
 }else{
  r=bufio.NewReaderSize(input,target)
 }''')
one('payload := make([]byte, maxPackedChunkBytes)\n\tvar decoded []byte','''var payload,decoded []byte
 if work==nil{
  payload=make([]byte,maxPackedChunkBytes)
 }else{
  if work.payload==nil{work.payload=make([]byte,maxPackedChunkBytes)}
  payload,decoded=work.payload,work.decoded
 }''')
one('decoded = make([]byte, maxPackedChunkBytes)\n\t\t}\n\t\tlogical, err := decodePackPayloadD','decoded = make([]byte, maxPackedChunkBytes)\n if work!=nil{work.decoded=decoded}\n\t\t}\n\t\tlogical, err := decodePackPayloadD')
x='func (s *Store) movePackWithCopy(id string, from, to tier, borrowed *[]byte) error {'
one(x,x+'''\nreturn s.movePackWithWorkspace(id,from,to,borrowed,nil)
}
func (s *Store) movePackWithWorkspace(id string,from,to tier,borrowed *[]byte,proof *ma1190Scratch)error{
 verify:=func(path string)(packInfo,[]packEntry,error){
  return verifyPackFileSeedWork(path,nil,nil,false,proof)
 }''')
a=s.index('func (s *Store) movePackWithWorkspace(');b=s.index('\n}',a)+2
f=s[a:b];assert f.count('verifyPackFile(')==2
s=s[:a]+f.replace('verifyPackFile(','verify(')+s[b:]
one('var copyBuffer []byte\n\tfor _, it := range items {','''var copyBuffer []byte
 var proof *ma1190Scratch
 if n:=ma1190Mode.Load();n!=0{proof=&ma1190Scratch{shareReader:n==2}}
 for _,it:=range items{''')
one('s.movePackWithCopy(it.ID, opt.From, opt.To, &copyBuffer)','s.movePackWithWorkspace(it.ID,opt.From,opt.To,&copyBuffer,proof)')
(p/'src/zeros3.go').write_text(s)
