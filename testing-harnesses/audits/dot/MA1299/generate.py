from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1298/src/zeros3.go').read_text()
stock=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
test=(p.parent/'ma1295/ma1295_test.go').read_text()
def cut(src,a,b):
 i=src.index(a);j=src.index(b,i)
 return src[i:j]
a='func (s *Store) findHistoryVersion('
b='func (s *Store) headReplicaVersion('
ref=cut(stock,a,b)
orig=cut(s,a,b)
assert ref==orig
code=cut(test,'func (s *Store) ma1295Find(','func TestMA1295SingleRetainedLookup(')
code=code.replace('ma1295Find(','findHistoryVersion(',1)
call='ma1295ReadHistoryVersion(payload,ns.hist.g.strs,id)'
assert code.count(call)==1
code=code.replace(call,'ns.hist.g.findHistoryInRow(payload,id)')
helper='''// findHistoryInRow validates the whole persisted row and reifies only
// its first matching version.
func (g *nsGen) findHistoryInRow(payload []byte,want string)(*historyVersionEntry,error){
 c,e:=newNSHistoryCursor(payload,g.strs)
 if e!=nil{return nil,e}
 uuid,canonical:=nsParseUUID(want)
 var wire nsHistoryWire
 var selected *historyVersionEntry
 for range c.total{
   if e:=c.next(&wire);e!=nil{return nil,e}
   if selected!=nil{continue}
   if wire.binaryID(){
     if !canonical||!bytes.Equal(wire.id,uuid[:]){continue}
   } else if !bytes.Equal(wire.id,[]byte(want)){continue}
   selected=wire.reify()
 }
 return selected,nil
}
'''
s=s.replace(orig,helper+'\n'+code,1)
(p/'src/zeros3.go').write_text(s)
fixture='''package main
import ("bytes";"errors";"fmt";"reflect";"runtime";"testing";"time")
'''+ref.replace('findHistoryVersion(','ma1299ReferenceFind(',1)+'\n'+test[test.index('func TestMA1295SingleRetainedLookup('):]
fixture=fixture.replace('TestMA1295SingleRetainedLookup','TestMA1299LookupAndRestore')
fixture=fixture.replace('expected,lookupErr:=s.findHistoryVersion','expected,lookupErr:=s.ma1299ReferenceFind')
fixture=fixture.replace('if mode==0{got,gotErr=s.findHistoryVersion','if mode==0{got,gotErr=s.ma1299ReferenceFind')
fixture=fixture.replace('s.ma1295Find','s.findHistoryVersion')
a='   mustOK(t,s.Close())\n  })'
assert fixture.count(a)==1
fixture=fixture.replace(a,'''   list,_,e:=s.ListVersions("b",target);mustOK(t,e)
   old:=list[0]
   entry,head,e:=s.headReplicaVersion("b",target,old.versionID);mustOK(t,e)
   if entry.manifestSHA256!=old.manifestSHA256 || entry.size!=old.size || head.TotalLength!=old.size{
       t.Fatal("replica metadata changed",entry,old)
   }
   restored,_,e:=s.RestoreObjectVersion("b",target,old.versionID);mustOK(t,e)
   if restored.manifestSHA256!=old.manifestSHA256{t.Fatal("restore identity changed")}
   _,payload,e:=s.GetObject("b",target);mustOK(t,e)
   if !bytes.Equal(payload,[]byte(fmt.Sprintf("%s generation 0",target))){t.Fatal("restored bytes differ")}
   mustOK(t,s.Close())
  })''')
assert 'ma1295' not in fixture
(p/'src/ma1299_test.go').write_text(fixture)
