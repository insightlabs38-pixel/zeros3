from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4196","MA4208")
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('[]string{"cdc", "stock", "window32", "window16"}','[]string{"cdc","stock","pieces","layout"}')
i=s.index('var sz, win int32')
j=s.index('ma4172Piece.Store(sz)',i)
s=s[:i]+'''var sz int32
                  win:=int32(16<<10)
                  ma4208Mode.Store(0)
                  if mode=="pieces"{ma4208Mode.Store(1)}
                  if mode=="layout"{ma4208Mode.Store(2)}
                  ma4208Offers.Store(0)
                  ma4208Applied.Store(0)
                  defer ma4208Mode.Store(0)
                  '''+s[j:]
one('t.Logf("MA4208 family=%s warm=', '''if ma4208Mode.Load()>0 && (ma4208Offers.Load()==0 || ma4208Applied.Load()!=int32(containers)){
    t.Fatalf("MA4208 geometry unexpectedly skipped offers=%d checks=%d containers=%d",ma4208Offers.Load(),ma4208Applied.Load(),containers)
}
t.Logf("MA4208 graph offers=%d verified_published=%d family=%s mode=%s warm=%t",ma4208Offers.Load(),ma4208Applied.Load(),family,mode,warm)
t.Logf("MA4208 family=%s warm=''')
b.write_text(s)
