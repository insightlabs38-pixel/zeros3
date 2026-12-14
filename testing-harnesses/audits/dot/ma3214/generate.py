from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
needle="page, err := srv.store.ListPartsPage(bucket, key, uploadID, partNumberMarker, maxParts)"
assert a.count(needle)==1
Path(sys.argv[2]).write_text(a.replace(needle,"page, err := ma3214Choose(srv.store, bucket, key, uploadID, partNumberMarker, maxParts)"))
