from pathlib import Path
import sys
z=Path(sys.argv[1]).read_text()
i=z.index('func readBundleManifests(');j=z.index('// readBundle fully',i)
base,manifest,tail=z[:i],z[i:j],z[j:]
assert manifest.count('([]bundleChunkDesc, error)')==1
manifest=manifest.replace('([]bundleChunkDesc, error)', '(bundleInventory171, error)',1)
manifest=manifest.replace('var plan []bundleChunkDesc','inventory := bundleInventory171{tried: !ma220ReadFold}',1)
manifest=manifest.replace('return nil,','return bundleInventory171{},')
assert 'if plan, err = appendManifestChunks(plan, m); err != nil {' in manifest
manifest=manifest.replace('if plan, err = appendManifestChunks(plan, m); err != nil {','if err = inventory.addManifest(m); err != nil {',1)
assert manifest.count('return plan, nil')==1
manifest=manifest.replace('return plan, nil','return inventory, nil')
old='''	st.ChunkOccurrences = int64(len(plan))
	if plan, err = planBundleChunks(plan); err != nil {'''
new='''	st.ChunkOccurrences = int64(inventory.occurrences)
	plan, err := inventory.finish()
	if err != nil {'''
assert tail.count(old)==2
tail=tail.replace(old,new)
assert tail.count('plan, err := readBundleManifests(')==2
tail=tail.replace('plan, err := readBundleManifests(','inventory, err := readBundleManifests(')
assert tail.count('if plan, err = appendManifestChunks(plan, m); err != nil {')==1
tail=tail.replace('if plan, err = appendManifestChunks(plan, m); err != nil {','if err := inventory.addManifest(m); err != nil {')
Path(sys.argv[2]).write_text(base+'var ma220ReadFold bool\n\n'+manifest+tail)
