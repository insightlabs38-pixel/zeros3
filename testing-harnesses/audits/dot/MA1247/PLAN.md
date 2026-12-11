# MA1247: protect foreground reads of the same physical remote pack

MA1244's fixed reserve knew its full-scan URLs ahead of time. That is
insufficient when a signed 4 KiB request reads the same underlying pack.
In this test only, mark the existing pack-scan context from the internal
pack reader, not from any request header or URL distinction. Include an
overlapping full read of the exact foreground pack, and require gate
counters to show both marked scans and ordinary GETs of that same object.
Keep stock, charge-only, and one/two slot experiments separate. Observe
exact outputs, held windows, and tail under both 3 ms and 12 ms local
origin delays. No production priority or format change.
