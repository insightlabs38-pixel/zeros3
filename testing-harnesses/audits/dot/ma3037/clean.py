from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
scratch=sys.argv[3]=="scratch"
def sub(old,new,n=1):
 global s
 assert s.count(old)==n,(old,s.count(old));s=s.replace(old,new)
sub("var ma3031Early atomic.Bool\n","")
sub("var ma3035BaseRows atomic.Bool\n","")
sub("var ma3034Mode atomic.Int32\n","")
sub("bundlePlanRows{tried: !ma3031Early.Load()}","bundlePlanRows{}",2)
sub("var ma3032Lazy atomic.Bool\n\n","")
sub('''	if !ma3032Lazy.Load() {
		return bundleReadFull(r, p, fmt.Sprintf("chunk %x payload", sum))
	}
''',"")
sub("ma3032ReadPayload(","readBundlePayload(",3)
sub('\tmode := ma3034Mode.Load()\n','')
sub('if mode&2 != 0 && isBinaryManifest(data) {','if isBinaryManifest(data) {')
if scratch:
 sub('if mode&1 != 0 && n <= 64<<10 {','if n <= 64<<10 {')
else:
 a=s.index('func readBundleManifests(');b=s.index('// readBundle fully parses',a)
 q=s[a:b];assert q.count('\tvar scratch []byte\n')==1
 s=s[:a]+q.replace('\tvar scratch []byte\n','',1)+s[b:]
 a=s.index('\t\tvar data []byte',s.index('func readBundleManifests'))
 b=s.index('\n\t\tif err != nil {',a)
 assert 'mode&1' in s[a:b]
 s=s[:a]+'\t\tdata, err := bundleReadN(hr, int(n), "manifest "+uuid)'+s[b:]
sub("ma3034AppendBinary(","appendVerifiedBundleBinaryRows(",2)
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
assert all(x not in s for x in ("ma3031","ma3032","ma3034","ma3035"))
Path(sys.argv[2]).write_text(s)
