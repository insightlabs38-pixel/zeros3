#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) repairScrubPack(")
b=s.index("func (p packInventoryFile) scrubID()",a)
stock=s[a:b].replace("repairScrubPack(","ma3164BaselinePack(",1)
anchor="	if _, err := io.CopyN(stage, src, info.size); err != nil {"
assert stock.count(anchor)==1
test=stock.replace("ma3164BaselinePack(","ma3164FilePack(",1).replace(anchor,'''	var dataSource io.Reader = src
	if src.body == nil {
		dataSource = src.File
	}
	if _, err := io.CopyN(stage, dataSource, info.size); err != nil {''',1)
Path(sys.argv[2]).write_text('package main\nimport ("context";"encoding/hex";"errors";"fmt";"io";"maps";"os";"path/filepath";"slices")\n'+stock+'\n'+test)
