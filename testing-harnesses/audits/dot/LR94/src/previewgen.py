#!/usr/bin/env python3
import sys
from pathlib import Path
base=Path(sys.argv[1]).read_text()
anchor=Path(sys.argv[2]).read_text()
a=base.index("func selectNativeDict(")
b=anchor.index("func selectAnchors194(")
prior=base[:a]+base[a:].replace("func selectNativeDict(", "func selectNativeDictPrior194(",1)
k=anchor[b:].replace("return selectNativeDict(batch, read, maxDict)","return selectNativeDictPrior194(batch, read, maxDict)")
wrapper='''func selectNativeDict(batch []compactCandidate, read func([32]byte) ([]byte,error), maxDict int) *packDict {
	return selectAnchors194(batch,read,maxDict,3)
}

'''
sys.stdout.write(prior[:a]+wrapper+k+"\n"+prior[a:])
