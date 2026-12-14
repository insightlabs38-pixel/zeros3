#!/usr/bin/env python3
"""Compose only the revision qualified in MA3040 into MA3039."""
from pathlib import Path
import re,sys
reader, portfolio, base, out = map(Path,sys.argv[1:])
a,b,c=[p.read_text() for p in (reader,portfolio,base)]
def norm(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
def take(s,x,y):
    i=s.index(x)
    return s[i:s.index(y,i)]
regions=[
 ("// verifying each, hands each verified manifest", "func readBundle("),
 ("type deltaSink struct {", "// readDeltaBundle fully parses"),
 ("\tif hdr.version == deltaChangesVersion {\n\t\tif len(bp.frame)", "\t\tpatch, err = decodeSnapshotDelta"),
 ("\tfor _, r := range shared {\n\t\t_, m, err := sink.baseManifest(r)", "\tst.ChunkOccurrences = int64(p.occurrences)"),
 ("func verifyDeltaFile(", "// ---- import "),
 ("func (s *Store) importDeltaBundle(", "// bundleKind says"),
]
only=a
for number,(x,y) in enumerate(regions):
    if number==3:
        target="\tfor _, r := range shared {\n\t\tif err := sink.basePlan(r, &p)"
    else:
        target=x
    old,new=take(a,x,y),take(c,target,y)
    assert old!=new and only.count(old)==1
    only=only.replace(old,new,1)
    if number==0:
        # MA3040 inserted only a blank line here, not a runtime edit.
        assert old.replace("identical.\nfunc","identical.\n\nfunc",1)==new
        continue
    assert b.count(old)==1, (x,b.count(old))
    b=b.replace(old,new,1)
assert norm(only)==norm(c)
assert b.count("deltaManifestDiff(refs, bp.refs, true)")==1
assert "if err := sink.basePlan(r, &p); err != nil" in b
assert "func readBundleManifests(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error, p *bundlePlanRows) error" in b
out.write_text(b)
