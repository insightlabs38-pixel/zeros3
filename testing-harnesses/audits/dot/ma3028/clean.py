from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3025WholeCatalog atomic.Bool\n\n"
assert s.count(m)==1
s=s.replace(m,"",1)
m="full != nil && ma3025WholeCatalog.Load() && s.ma3025SmallCatalog(ents)"
assert s.count(m)==1
s=s.replace(m,"full != nil && s.smallSnapshotCatalogScratch(ents)",1)
s=s.replace("ma3025SmallCatalog","smallSnapshotCatalogScratch")
assert "ma3025" not in s
Path(sys.argv[2]).write_text(s)
