from pathlib import Path
import sys
p,t,q=map(Path,sys.argv[1:])
s=p.read_text();a=s.index('func discoverSyncFiles(');b=s.index('// syncDirectory is M6C',a)
test=t.read_text()
for imp in ('runtime','sync/atomic','time'):
    test=test.replace(f' "{imp}"\n','')
test=test.replace(' "fmt"',' "fmt"\n "io/fs"')
i=test.index('var ma4342Mode')
j=test.index('func TestMA4342DirWalkLexicalExactness',i)
test=test[:i]+test[j:]
a0=test.index(' f,s,err:=discoverSyncFiles(root)')
test=test[:a0]+''' f,s,err:=discoverSyncFiles(root);mustOK(t,err)
 if len(f)!=1025||len(s)!=3{t.Fatal("fixture count",len(f),len(s))}
 t.Log("MA4356 exact lexical discovery and filesystem types")
}
'''
test=test.replace('MA4342DirWalkLexicalExactness','MA4356PathDiscoveryExact')
test=test.replace('for mode:=range 4{','{').replace('ma4342Mode.Store(uint32(mode));','').replace(',mode','')
test=test.replace('discoverSyncFiles(panel.root)','ma4356StockDiscovery(panel.root)',1).replace('ma4342DiscoverSyncFiles(panel.root)','discoverSyncFiles(panel.root)')
test=test.replace('a,b,err:=discoverSyncFiles(".")','a,b,err:=ma4356StockDiscovery(".")').replace('ma4342DiscoverSyncFiles(".")','discoverSyncFiles(".")')
needle=' f,s,err:=discoverSyncFiles(root);mustOK(t,err)'
assert test.count(needle)==1
test=test.replace(needle,''' t.Run("parent",func(t *testing.T){
  child:=filepath.Join(base,"visit")
  mustOK(t,os.Mkdir(child,0755))
  t.Chdir(child)
  for _,path:=range []string{filepath.Join("..",relative),filepath.Join("..",relative,"alias") + string(os.PathSeparator)}{
   wa,wb,we:=ma4356StockDiscovery(path)
   ga,gb,ge:=discoverSyncFiles(path)
   if fmt.Sprint(we)!=fmt.Sprint(ge)||!reflect.DeepEqual(wa,ga)||!reflect.DeepEqual(wb,gb){t.Fatal("parent relative case changed",path)}
  }
 })
'''+needle)
q.write_text(test+'\n'+s[a:b].replace('func discoverSyncFiles(', 'func ma4356StockDiscovery('))
