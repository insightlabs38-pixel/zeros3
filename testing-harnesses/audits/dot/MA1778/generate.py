from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (store *Store) gcOffline');b=s.index('// 13c. Offline compaction',a)
q=s[a:b]
o='\tfor _, p := range unreachableManifestPaths {'
assert q.count(o)==1
q=q.replace(o,'''if ma1778EmptyRetire{
  ma1778Removed=ma1778RetireEmptyParents(filepath.Join(store.root,"chunks"),unreachableChunkPaths)
 }
 for _,p:=range unreachableManifestPaths{''')
helper='''var ma1778EmptyRetire bool
var ma1778Removed int

// Test-only: invoke only inside a successfully applying, exclusively owned
// offline pass, after the original chunk deletes. This does not visit any
// old empty shards without a chunk deleted in this pass.
func ma1778RetireEmptyParents(root string, deleted []string) (removed int) {
 prefix:=root+string(filepath.Separator)
 var lastLeaf,lastParent string
 drop:=func(path string){
  if path!=""&&syscall.Rmdir(path)==nil{removed++}
 }
 for _,p:=range deleted{
  rel,ok:=strings.CutPrefix(p,prefix)
  if !ok||len(rel)!=70||rel[2]!=byte(filepath.Separator)||rel[5]!=byte(filepath.Separator)||
    rel[0:2]!=rel[6:8]||rel[3:5]!=rel[8:10]||!isHexDigestSHA256(rel[6:]){continue}
  leaf,parent:=p[:len(prefix)+5],p[:len(prefix)+2]
  if leaf!=lastLeaf{
   drop(lastLeaf)
   lastLeaf=leaf
  }
  if parent!=lastParent{
   drop(lastParent)
   lastParent=parent
  }
 }
 drop(lastLeaf);drop(lastParent)
 return
}

'''
p.write_text(s[:a]+helper+q+s[b:])
