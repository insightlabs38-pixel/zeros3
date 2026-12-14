from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
for old,new in [
    ('''f := &wholePrefetch{s: s, st: s.packSnap(), ahead: remoteAheadBytes, pages: map[wholePage]struct{}{}}
\tif rs, err := remoteStoreFor(s.root); err == nil {
\t\tf.ahead = rs.aheadBytes()
\t}''','''f := &wholePrefetch{s: s, st: s.packSnap(), ahead: ma3297Ahead(s.root), pages: map[wholePage]struct{}{}}'''),
    ('''ahead := remoteAheadBytes
\tif rs, err := remoteStoreFor(m.s.root); err == nil {
\t\tahead = rs.aheadBytes()
\t}''','''ahead := ma3297Ahead(m.s.root)'''),
    ('''func readRemoteConfig(root string) (remoteConfig, error) {''','''func readRemoteConfig(root string) (remoteConfig, error) {
        if want:=ma3297Watch.Load();want!=nil && *want==root{ma3297Opens.Add(1)}'''),
]:
    assert s.count(old)==1,old
    s=s.replace(old,new)
s+='''
var ma3297On atomic.Bool
var ma3297Watch atomic.Pointer[string]
var ma3297Opens atomic.Int64
func ma3297Ahead(root string) int64 {
    if !ma3297On.Load(){
        if rs,e:=remoteStoreFor(root);e==nil{return rs.aheadBytes()}
        return remoteAheadBytes
    }
    if v,ok:=remoteStores.Load(filepath.Clean(root));ok{return v.(*remoteStore).aheadBytes()}
    return remoteAheadBytes
}
'''
b.write_text(s)
