from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
sub('var ma3031Early atomic.Bool','var ma3031Early atomic.Bool\nvar ma3035BaseRows atomic.Bool')
sub('baseManifest func(bundleManifestRef) ([]byte, manifestV1, error)','baseManifest func(bundleManifestRef) ([]byte, manifestV1, error)\n\tbasePlan func(bundleManifestRef,*bundlePlanRows) error')
sub('|| sink.baseManifest == nil {','|| (sink.baseManifest == nil && sink.basePlan == nil) {')
sub('''	for _, r := range shared {
		_, m, err := sink.baseManifest(r)''','''	for _, r := range shared {
		if ma3035BaseRows.Load() && sink.basePlan!=nil {
			if err:=sink.basePlan(r,&p);err!=nil{return BundleStats{},err}
			continue
		}
		_, m, err := sink.baseManifest(r)''')
sub('''return readDeltaBundleWithBase(f, store.resolveDeltaBase, deltaSink{baseRef: store.checkBaseRef, baseManifest: store.readBundleManifest})''','''var h=packHandles{scratch:true}
	defer h.close()
	return readDeltaBundleWithBase(f, store.resolveDeltaBase, deltaSink{baseRef: store.checkBaseRef, baseManifest: store.readBundleManifest,
		basePlan:func(r bundleManifestRef,p *bundlePlanRows)error{return store.readBundlePlanRows(r,&h,p)}})''')
m='baseManifest: s.readBundleManifest,'
assert s.count(m)==1
i=s.index('func (s *Store) importDeltaBundle(')
j=s.index('st, err := readDeltaBundleWithBase',i)
s=s[:j]+"var baseH=packHandles{scratch:true}\n\tdefer baseH.close()\n\t"+s[j:]
sub(m,m+'\n\t\tbasePlan:func(r bundleManifestRef,p *bundlePlanRows)error{return s.readBundlePlanRows(r,&baseH,p)},')
Path(sys.argv[2]).write_text(s)
