import sys,re
from pathlib import Path
orig,raw,labels=[Path(f).read_text() for f in sys.argv[1:4]]
out=Path(sys.argv[4])
common='package main\nimport("bufio";"bytes";"crypto/sha256";"encoding/binary";"fmt";"io";"runtime";"slices";"sync")\n'
for s,n in [(orig,"Stock"),(raw,"Raw"),(labels,"Labels")]:
    a=s.index('type bundleRecordPipe struct')
    b=s.index('// readBundleManifests',a)
    c=s.index('func readBundle(r io.Reader')
    d=s.index('// inspectBundleHeader',c)
    m=s[a:b]+s[c:d]
    # Clone only the compared implementation and parameters; remain on
    # exactly the same owner checksum, decoder and manifest reader.
    for x in ["bundleRecordPipe","bundleRecordSlot","newBundleRecordPipe","bundleRecordInflight","bundleRecordInflightBytes","bundleRecordWorkers","readBundle"]:
        m=re.sub(r"\b"+x+r"\b","ma2668"+n+x,m)
    (out/("arm_"+n.lower()+"_test.go")).write_text(common+m)
