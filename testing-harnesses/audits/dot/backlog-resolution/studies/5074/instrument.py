from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode()
a=s.index('func (e *lzrcEncoder) encodeBlock(');z=s.index('\n// repLen',a);x=s[a:z]
def add(needle,after):
 global x
 assert x.count(needle)==1,needle;x=x.replace(needle,needle+after)
add('limit int) ([]byte, bool) {\n',' if lzrcStage5074!=nil{lzrcStage5074("encoder-start",0)}\n')
add('stale := lzrcPriceEvery\n',' if lzrcStage5074!=nil{lzrcStage5074("setup-done",0)}\n')
add('if stale >= lzrcPriceEvery {\n',' if lzrcStage5074!=nil{lzrcStage5074("price-start",pos-e.dict)}\n')
add('e.updatePrices()\n',' if lzrcStage5074!=nil{lzrcStage5074("price-end",pos-e.dict)}\n')
x=x.replace('n := e.parse(pos, end)','if lzrcStage5074!=nil{lzrcStage5074("parse-start",pos-e.dict)}\n n := e.parse(pos, end)\n if lzrcStage5074!=nil{lzrcStage5074("parse-end",pos-e.dict+n)}')
add('pos = e.emit(pos, n)\n',' if lzrcStage5074!=nil{lzrcStage5074("emit-end",pos-e.dict)}\n')
add('out := e.rc.finish()\n',' if lzrcStage5074!=nil{lzrcStage5074("finish-end",len(src))}\n')
s=s[:a]+'var lzrcStage5074 func(string,int) // test-only\n'+x+s[z:]
a=s.index('func (e *lzrcEncoder) parse(');z=s.index('\nfunc (e *lzrcEncoder) account(',a);x=s[a:z]
needle='for k := 0; k < last; k++ {\n';assert x.count(needle)==1
x=x.replace(needle,needle+' if lzrcStage5074!=nil&&k&63==0{lzrcStage5074("parse-64",pos-e.dict+k)}\n')
s=s[:a]+x+s[z:]
Path(sys.argv[2]).write_text(s)
