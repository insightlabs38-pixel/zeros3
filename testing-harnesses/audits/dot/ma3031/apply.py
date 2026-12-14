from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func readBundleManifests(")
b=s.index("// readBundle fully parses",a)
q=s[a:b]
m=") ([]bundleChunkDesc, error) {\n\tvar plan []bundleChunkDesc"
assert q.count(m)==1
q=q.replace(m,", p *bundlePlanRows) error {",1)
q=q.replace("return nil, ","return ")
m="if plan, err = appendManifestChunks(plan, m); err != nil {"
assert q.count(m)==1
q=q.replace(m,"if err = p.appendManifest(m); err != nil {",1)
q=q.replace("return plan, nil","return nil",1)
s=s[:a]+"var ma3031Early atomic.Bool\n\n"+q+s[b:]
old='''	plan, err := readBundleManifests(hr, refs, sink.manifest)
	if err != nil {
		return BundleStats{}, err
	}
	st.ChunkOccurrences = int64(len(plan))
	if plan, err = planBundleChunks(plan); err != nil {
		return BundleStats{}, err
	}'''
assert s.count(old)==1
s=s.replace(old,'''	p := bundlePlanRows{tried: !ma3031Early.Load()}
	if err := readBundleManifests(hr, refs, sink.manifest,&p); err != nil {return BundleStats{},err}
	st.ChunkOccurrences=int64(p.occurrences)
	plan,err:=planBundleChunks(p.rows)
	if err!=nil{return BundleStats{},err}''',1)
old='''	plan, err := readBundleManifests(hr, transferred, sink.manifest)
	if err != nil {
		return BundleStats{}, err
	}'''
assert s.count(old)==1
s=s.replace(old,'''	p := bundlePlanRows{tried: !ma3031Early.Load()}
	if err := readBundleManifests(hr, transferred, sink.manifest, &p); err != nil {return BundleStats{},err}''',1)
a=s.index('p := bundlePlanRows{tried: !ma3031Early.Load()}',s.index("func readDeltaBundleWithBase"))
b=s.index("\tvar uniqueBytes int64",a)
q=s[a:b].replace('if plan, err = appendManifestChunks(plan, m);','if err = p.appendManifest(m);',1)
q=q.replace('st.ChunkOccurrences = int64(len(plan))','st.ChunkOccurrences=int64(p.occurrences)',1)
q=q.replace('if plan, err = planBundleChunks(plan); err != nil {','plan,err:=planBundleChunks(p.rows)\n\tif err != nil {',1)
assert 'appendManifestChunks' not in q and 'len(plan)' not in q
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
