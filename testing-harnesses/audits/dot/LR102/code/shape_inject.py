#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('var partOpens102, partReads102, partFetches102 atomic.Int64','var partOpens102, partReads102, partFetches102 atomic.Int64\nvar shapeOpens102, shapeReads102 atomic.Bool')
s=s.replace('partOpens102.Add(1)','partOpens102.Add(1)\n if shapeOpens102.Load(){time.Sleep(250*time.Microsecond)}',1)
s=s.replace('partFetches102.Add(1)','partFetches102.Add(1)\n if shapeReads102.Load(){time.Sleep(250*time.Microsecond)}',1)
sys.stdout.write(s)
