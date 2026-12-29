"""Exact extraction of frozen owner CDC v1 into a standalone comparison harness."""
from pathlib import Path
import hashlib,re,sys
s=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"
s=s.decode()
names=("cdcMinChunkSize","cdcTargetChunkSize","cdcMaxChunkSize","cdcMaskS","cdcMaskL","cdcGearSeed")
defs=[re.search(r'^\s*'+k+r'\s*=.*$',s,re.M).group().strip() for k in names]
start=s.index("var gearTable = buildGearTable()")
end=s.index("// =============================================================================\n// 3a.",start)
code="package main\nimport (\"crypto/sha256\";\"encoding/binary\";\"fmt\")\nconst (\n"+"\n".join(defs)+"\n)\n"+re.search(r'^const cdcMaskLookback\s*=.*$',s,re.M).group()+"\n"+s[start:end]
Path(sys.argv[2]).write_text(code)
