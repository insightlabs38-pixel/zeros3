from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='type strIntern struct {\n'
assert s.count(needle)==1
s=s.replace(needle,'''var ma2073Mode atomic.Bool

type strIntern struct {
 ma2073Last string
 ma2073Bucket int
''')
a=s.index('func decodeJournalBinPutTo(');b=s.index('func newStoreJournalCompact',a)
r=s[a:b]
q='journalBinKey(&r, p.Bucket, &p.Key, ck)'
assert r.count(q)==1
r=r.replace(q,'''var rawKey []byte
 delayed:=ma2073Mode.Load()&&in!=nil&&ck!=nil
 if delayed{rawKey=r.textBytes()}else{journalBinKey(&r,p.Bucket,&p.Key,ck)}''')
q='if p.Bucket == "" || p.Key == "" || len(r.rest) != 0 {'
assert r.count(q)==1
r=r.replace(q,'''if delayed{
  prev:=in.ma2073Last
  nb:=len(p.Bucket)
  if hasPrev&&len(prev)==nb+1+len(rawKey)&&in.ma2073Bucket==nb&&prev[:nb]==p.Bucket&&prev[nb+1:]==string(rawKey){
   *ck=prev
  }else{
   var sb strings.Builder
   sb.Grow(nb+1+len(rawKey));sb.WriteString(p.Bucket);sb.WriteByte(0);sb.Write(rawKey)
   *ck=sb.String()
   if hasPrev{in.ma2073Last,in.ma2073Bucket=*ck,nb}
  }
  p.Key=(*ck)[nb+1:]
 }
 '''+q)
p.write_text(s[:a]+r+s[b:])
