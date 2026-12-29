import json,pathlib,sys
p=pathlib.Path(__file__).parent/'out'
a=json.loads((p/'result.json').read_text())
b=json.loads((p/'replay.json').read_text())
def semantic(r):return [[s['n'],s['manifest_sha'],s['files'],s['tree_blobs']] for s in r['snapshots']]
assert semantic(a)==semantic(b)
assert a['check']==b['check']==0 and a['binary_sha']==b['binary_sha']
assert a['source_count']==b['source_count']==263
# Actual per-repository CDC parameters are randomly initialized. Separate
# encrypted repositories need not have identical physical chunk partitions.
def geometry(r):return [[s['n'],s['data_blobs'],len(s['packs']),s['previous_pack_overlap'],s['pack_bytes']] for s in r['snapshots']]
print(json.dumps({'exact_semantic':True,'initial_overstrong_data_blob_count_comparator':False,'semantic':semantic(a),'geometries':[geometry(a),geometry(b)]},sort_keys=True,separators=(',',':')))
