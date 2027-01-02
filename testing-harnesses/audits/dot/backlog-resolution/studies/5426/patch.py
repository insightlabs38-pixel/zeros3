from pathlib import Path
import sys,subprocess,re
p=Path(sys.argv[1]);root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'5424/instrument.py'),str(p)],check=True)
s=p.read_text()
a=' dictionaryMemo5424 bool\n dictionaryHits5424, dictionaryMisses5424 int64\n';assert s.count(a)==1;s=s.replace(a,'')
a='if !g.m.dictionaryMemo5424||len(g.keys)!=1';assert s.count(a)==1;s=s.replace(a,'if len(g.keys)!=1')
a='if e.key!=nil{g.m.dictionaryHits5424++;return e.key,e.hash,true}';b='''if e.key!=nil{
  // The cache may be evicted by reserve. The working key is held in the
  // ordinary group scratch, not a borrowed cache allocation.
  g.key=append(g.key[:0],e.key...)
  return g.key,e.hash,true
 }''';assert s.count(a)==1;s=s.replace(a,b)
a='k:=g.keyBytes(b,r);h:=g.m.hash(k,g.t.level);g.m.dictionaryMisses5424++';assert s.count(a)==1;s=s.replace(a,'k:=g.keyBytes(b,r);h:=g.m.hash(k,g.t.level)')
a='if g.m.take(int64(len(k))){e.key=bytes.Clone(k);e.key=e.key[:len(e.key):len(e.key)];e.hash=h;d.charged+=int64(len(k))}'
b='cost:=int64(len(k)+15)&^15\n if g.m.take(cost){e.key=bytes.Clone(k);e.key=e.key[:len(e.key):len(e.key)];e.hash=h;d.charged+=cost}';assert s.count(a)==1;s=s.replace(a,b)
names={'dictionaryBatch5424':'dictionaryBatch','dictionaryMemo5424':'dictMemo','dictionaryMemoEntry5424':'bagDictMemoEntry','dictionaryKey5424':'dictionaryKey','findHashed5424':'findHashed'}
# name the type separately from the field
s=s.replace('type dictionaryMemo5424 struct','type bagDictMemo struct').replace('*dictionaryMemo5424','*bagDictMemo').replace('&dictionaryMemo5424{','&bagDictMemo{')
for a,b in names.items():s=re.sub(r'\b'+a+r'\b',b,s)
s=s.replace('// Test-only direct relation-to-hash-group dictionary key and hash memo.','// Direct relation-to-hash-group canonical dictionary key and hash memo.')
p.write_text(s)
