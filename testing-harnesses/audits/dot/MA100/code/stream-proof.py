import hashlib
import re
import sys
import pathlib
root = pathlib.Path(sys.argv[1])
def receipts(prefix):
    out=[]
    for f in [root/f"{prefix}-native-exact.log", *sorted(root.glob(f"{prefix}-*.dex.log")), *sorted(root.glob(f"{prefix}-*.dll.log"))]:
        text=f.read_text()
        assert re.search("^PASS$",text,re.M), f.name
        for line in text.splitlines():
            x = line.split("native\t",1)
            if len(x)==1: continue
            fixture,k,auto,n,source,meta,components=x[1].split("\t")
            hashes=components.split(",")
            assert len(hashes)==int(n)
            ordered = hashlib.sha256(b"".join(bytes.fromhex(h) for h in hashes)).hexdigest()
            out.append((fixture,k,auto,n,source,meta,ordered))
    return sorted(out)
base,variant=receipts("base"),receipts("class")
assert len(base)==48 and base==variant
print("fixture\tk0\tauto\tcomponents\tinput_sha256\tmeta_sha256\tordered_component_digests_sha256")
for row in base: print("\t".join(row))
