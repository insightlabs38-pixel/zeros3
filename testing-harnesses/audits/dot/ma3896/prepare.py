from pathlib import Path
import sys
a,b,c,d=map(Path,sys.argv[1:])
s=a.read_text().replace('MA3876','MA3896').replace('ma3876Mode','ma3896Unused').replace('"runtime"','"context"\n "sort"').replace('"time"','')
s=s.replace('var ma3896Unused int','').replace('defer func(){ma3896Unused=0}()','').replace('[]int{24,4096,65536}','[]int{24,4095,4096,65536}')
x=s.index('ma3896Unused=0;want:=')
z=s.index('   t.Logf("MA3896 exact',x)
s=s[:x]+'''want:=ma3896ReferenceIndex(codec,rows)
   eq:=func(a,b carIndexRec)bool{return a.mh==b.mh&&a.offset==b.offset&&bytes.Equal(a.digest,b.digest)}
   if got:=buildCARIndex(codec,rows);!bytes.Equal(got,want)||!slices.EqualFunc(original,rows,eq){t.Fatal("copied helper bytes or caller ownership changed")}
   copyRows:=slices.Clone(rows)
   if got:=carBuildOwnedIndex(codec,copyRows);!bytes.Equal(got,want){t.Fatal("owned helper bytes changed")}
'''+s[z:]
x=s.index('func TestMA3896PublicIndex')
s=s[:x]
d0=d.read_text();x=d0.index('func buildCARIndex(');z=d0.index('const (\n\tcarIndexNone',x)
s+=d0[x:z].replace('func buildCARIndex(','func ma3896ReferenceIndex(')
pub=c.read_text().replace('MA3838','MA3896')
x='for _,name:=range []string{"sample-v1.car","sample-wrapped-v2.car","sample-v2-indexless.car"}'
assert pub.count(x)==1
pub=pub.replace(x,x[:-1]+',"wide-derived-v2"}')
x='raw,e:=os.ReadFile(filepath.Join(os.Getenv("MA3896_ASSETS"),name));mustOK(t,e)'
assert pub.count(x)==1
pub=pub.replace(x,'''var raw []byte
    if name=="wide-derived-v2" {
      blocks:=repTestBlocks(4608,300,3896)
      raw=repTestCARv2(repTestCAR(blocks),blocks)
      check,e:=buildCAR(bytes.NewReader(raw),int64(len(raw)));mustOK(t,e)
      if len(check.refs)!=4608||check.indexMode!=carIndexDerived {t.Fatal("wide native index was not derived")}
    } else {var e error;raw,e=os.ReadFile(filepath.Join(os.Getenv("MA3896_ASSETS"),name));mustOK(t,e)}''')
s+=pub
s+='\nfunc TestMA3896SignedEndMarker(t *testing.T) { t.Log("MA3896 exact: signed group runs in the same receipt") }\n'
assert 'ma3896Unused' not in s
# The four signed cases are counted by the selected subtest passes, not a stand-alone marker.
s=s[:s.index('\nfunc TestMA3896SignedEndMarker')]
b.write_text(s)
