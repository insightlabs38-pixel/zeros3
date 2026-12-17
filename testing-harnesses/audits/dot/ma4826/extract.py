from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def cut(lo,hi):
 i=s.index(lo)
 return s[i:s.index(hi,i)].strip()
types=cut("type snapshotEntryV1 struct","\n// validSnapshotID")
codec=cut("func encodeSnapshotDescriptor(","\n// The descriptor codec")
more=cut("func snapJSONPlain(","\n// snapJSONReader")
start=more.index("\t\t\tb = append(b, "+'\x60{"key":\x60'+"...)")
stop=more.index("\t\t\tb = append(b, '}')",start)+len("\t\t\tb = append(b, '}')")
records="\n".join(x[2:] for x in more[start:stop].splitlines())
b.write_text('''package portable

import("encoding/binary";"encoding/json";"fmt";"hash/crc32";"strconv";"time")
const snapshotMagic="ZSS1"
const snapshotFormatVersion=1
const snapshotHeaderSize=10
const maxSnapshotPayload=256*1024*1024
var castagnoliTable = crc32.MakeTable(crc32.Castagnoli)
'''+types+"\n"+codec+"\n"+more+"\nfunc appendPortableRow(b []byte,e *snapshotEntryV1) []byte {\n"+records+"\n\treturn b\n}\n")
