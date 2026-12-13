from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type projectionTree struct')
b=s.index('type projectionCursor struct',a)
text=s[a:b].rstrip().split('\n// projectionCursor',1)[0].replace('newProjectionTree','ma2666StockTree').replace('projectionTree','ma2666DenseTree')
Path(sys.argv[2]).write_text('package main\nimport ("cmp"; "slices")\n'+text)
