#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
start=a.index('func parseBundleManifest(');stop=a.index('\nfunc appendManifestChunks(',start)
f=a[start:stop]
sig='func parseBundleManifest(uuid string, data []byte, want [32]byte) (manifestV1, error) {'
assert f.count(sig)==1
f=f.replace(sig+'''
	var m manifestV1''',sig+'''
	var work manifestV1
	return parseBundleManifestReuse(uuid, data, want, &work)
}

func parseBundleManifestReuse(uuid string, data []byte, want [32]byte, m *manifestV1) (manifestV1, error) {
	old := m.Chunks
	// JSON decoding may reuse fields in slice entries. Zero the entire saved
	// capacity so omitted fields are handled exactly as for a new manifest.
	if cap(old) <= 8192 {
		clear(old[:cap(old)])
		old = old[:0]
	} else {
		old = nil
	}
	*m = manifestV1{Chunks: old}''')
assert 'parseBundleManifestReuse' in f
f=f.replace('unmarshalManifest(data, &m)','unmarshalManifest(data, m)').replace('return m,','return *m,')
a=a[:start]+f+a[stop:]
start=a.index('func readBundleManifests(');stop=a.index('func readBundle(',start)
f=a[start:stop]
f=f.replace('var plan []bundleChunkDesc','var plan []bundleChunkDesc\n var manifestWork manifestV1',1).replace('m, err := parseBundleManifest(uuid, data, ref.sha)','m, err := parseBundleManifestReuse(uuid, data, ref.sha, &manifestWork)',1)
a=a[:start]+f+a[stop:]
Path(sys.argv[2]).write_text(a)
