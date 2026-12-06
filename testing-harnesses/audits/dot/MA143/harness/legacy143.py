#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) stageRecordsParallel(")
b=s.index("\n// publishPack verifies",a)
method=s[a:b].replace("stageRecordsParallel(", "stageLegacy143(", 1)
Path(sys.argv[2]).write_text('package main\nimport "bytes"\n'+method)
