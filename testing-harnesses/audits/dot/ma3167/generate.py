#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace("TestMA3164PhysicalRepairBareFile","TestMA3167IndependentLocalRepair")
s=s.replace("MA3164_FIXTURES", "MA3167_FIXTURES")
a='"lr735", "fixture", "curl-8.24.0.tar.gz"'
assert s.count(a)==1
s=s.replace(a,'"lr803", "fixture", "libarchive-3.8.9.tar.gz"')
s=s.replace("12<<20","20<<20").replace("10<<20","16<<20")
a="[7][3]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}, {1, 2, 0}}"
assert s.count(a)==1
s=s.replace(a,"[6][3]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}}")
s=s.replace("MA3164 exact whole repair runs=21","MA3167 exact independent whole repairs=18")
Path(sys.argv[2]).write_text(s)
