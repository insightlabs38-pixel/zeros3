from pathlib import Path
s=Path('base.go.txt').read_text()
def block(start,stop):
 i=s.index('func '+start+'(');j=s.index(stop,i)
 return s[i:j]
core=block('projectionHintPositions','func projectionReadRows(')
core+=block('projectionTraverse','// projectionReplicationDiscovery')
core+=block('encodeSnapshotDescriptor','// decodeSnapshotDescriptor')
core+=block('wireAWSChunkSize','func postNativeStream(')
for name in ('projectionHintPositions','projectionTraverse','encodeSnapshotDescriptor','wireAWSChunkSize','nativeStreamWireBytes'):
 core=core.replace(name+'(','ma25Stock_'+name+'(')
Path('ma25_oracle_test.go').write_text('package main\nimport ("bytes";"strconv";"encoding/binary";"encoding/json";"fmt";"crypto/sha256";"hash/crc32";"slices";"maps")\n'+core)
