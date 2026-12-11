from pathlib import Path
import re,sys
p=Path(sys.argv[1])
s=p.read_text()
s,n=re.subn(r'^\tsegInlineManifestMax\s*= 64 << 10 // larger manifests stay files\n','',s,count=1,flags=re.M)
assert n == 1
needle='var (\n\t// segTargetBytes'
assert s.count(needle)==1
s=s.replace(needle,'var (\n\tsegInlineManifestMax = 64 << 10 // test-only variable\n\t// segTargetBytes')
p.write_text(s)
