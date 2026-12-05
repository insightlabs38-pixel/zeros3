from pathlib import Path
import json, struct, sys
source=Path(sys.argv[1])
target=Path(sys.argv[2])
target.mkdir(parents=True,exist_ok=True)
for path in sorted(source.glob("*.header.json")):
 data=path.read_bytes()
 meta=json.loads(data)
 maxend=max(row["data_offsets"][1] for key,row in meta.items() if key!="__metadata__")
 (target/(path.name+".safetensorshdr")).write_bytes(struct.pack("<Q",len(data))+data)
 (target/(path.name+".safetensorshdr.size")).write_text(str(len(data)+8+maxend))
