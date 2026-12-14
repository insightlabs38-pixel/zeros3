from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new,n=1):
 global s
 assert s.count(old)==n,(old,s.count(old));s=s.replace(old,new)
sub("var ma3031Early atomic.Bool\n","")
sub("var ma3035BaseRows atomic.Bool\n","")
sub("bundlePlanRows{tried: !ma3031Early.Load()}","bundlePlanRows{}",2)
sub("var ma3032Lazy atomic.Bool\n\n","")
sub('''	if !ma3032Lazy.Load() {
		return bundleReadFull(r, p, fmt.Sprintf("chunk %x payload", sum))
	}
''',"")
sub("ma3032ReadPayload(","readBundlePayload(",3)
sub('\tbaseManifest func(bundleManifestRef) ([]byte, manifestV1, error)\n','')
sub('(sink.baseManifest == nil && sink.basePlan == nil)','sink.basePlan == nil')
a=s.index('\tfor _, r := range shared {\n\t\tif ma3035BaseRows.Load()')
b=s.index('\n\tst.ChunkOccurrences',a)
s=s[:a]+'''	for _, r := range shared {
		if err:=sink.basePlan(r,&p);err!=nil{return BundleStats{},err}
	}
'''+s[b:]
sub('baseManifest: store.readBundleManifest,','')
sub('\t\tbaseManifest: s.readBundleManifest,\n','')
assert all(x not in s for x in ("ma3031","ma3032","ma3035"))
Path(sys.argv[2]).write_text(s)
