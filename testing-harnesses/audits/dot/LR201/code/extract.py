#!/usr/bin/env python3
import pathlib
import re
import sys
s = pathlib.Path(sys.argv[1]).read_text()
def section(start, end):
    a = s.index(start)
    return s[a:s.index(end, a)]
print('package lr201\nimport ("encoding/json";"encoding/binary";"errors";"fmt";"hash/crc32";"time")')
for name in ("snapshotMagic", "snapshotHeaderSize", "snapshotFormatVersion", "maxSnapshotPayload"):
    v = re.search(r"(?m)^\s+" + name + r"\s*=\s*([^\n]+)$", s)
    assert v, name
    print("const " + name + " = " + v[1])
print('var castagnoliTable=crc32.MakeTable(crc32.Castagnoli)')
print(section('type snapshotEntryV1 struct', '// validSnapshotID reports'))
print(section('func encodeSnapshotDescriptor(', 'func snapshotPayload178('))
print(section('func snapshotHeader178(', 'func snapshotFrame178('))
