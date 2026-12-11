from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1190/src/zeros3.go').read_text()
x='type ma1190Scratch struct{payload,decoded []byte; reader *bufio.Reader; shareReader bool}'
assert s.count(x)==1
s=s.replace(x,'''// moveVerifyWorkspace is private to one applied move batch. Verification
// does not expose its storage and releases the reader's file on return.
type moveVerifyWorkspace struct {payload,decoded []byte; reader *bufio.Reader}''',1)
s=s.replace('if work!=nil&&work.shareReader{','if work!=nil{',1).replace('ma1190Scratch','moveVerifyWorkspace')
x='''var proof *moveVerifyWorkspace
 if n:=ma1190Mode.Load();n!=0{proof=&moveVerifyWorkspace{shareReader:n==2}}'''
assert s.count(x)==1
s=s.replace(x,'var proof moveVerifyWorkspace',1)
x='s.movePackWithWorkspace(it.ID,opt.From,opt.To,&copyBuffer,proof)'
assert s.count(x)==1
s=s.replace(x,'s.movePackWithWorkspace(it.ID,opt.From,opt.To,&copyBuffer,&proof)',1)
assert 'ma1190' not in s
(p/'src/zeros3.go').write_text(s)
