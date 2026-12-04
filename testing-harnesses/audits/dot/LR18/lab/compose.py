#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
plan=Path('lr18_plan.go').read_text()
binary=Path('lr18_binary.go').read_text()
direct=Path('lr18_direct.go').read_text()
add=plan[plan.index('type lr18Manifest'):plan.index('// The exact canonical check')]
add+=binary[binary.index('func lr18BinaryView('):]
add+=direct[direct.index('func lr18ScanDirect('):]
rename={
 'lr18Manifest':'bundleProjectedManifest','lr18JSONRules':'bundleProjectedManifestRules',
 'lr18Stock':'appendBundleManifestStock','lr18BinaryView':'decodeBinaryManifestView',
 'lr18ScanDirect':'scanBundleManifestChunksDirect','lr18DirectRows':'appendBundleCanonicalChunks',
 'lr18Dispatch':'appendBundleManifestProjected',
}
for x,y in rename.items():add=add.replace(x,y)
prof=a.index('// readBundleManifests reads exactly')
a=a[:prof]+add+'\n'+a[prof:]
x='''		m, err := parseBundleManifest(uuid, data, ref.sha)
		if err != nil {
			return nil, err
		}
		if plan, err = appendManifestChunks(plan, m); err != nil {'''
assert a.count(x)==1
a=a.replace(x,'''		if plan, _, err = appendBundleManifestProjected(plan, bundleProjectedManifest{id:uuid,raw:data,want:ref.sha}); err != nil {''')
Path(sys.argv[2]).write_text(a)
