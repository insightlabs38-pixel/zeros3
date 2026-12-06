#!/usr/bin/env python3
"""Avoid partial scratch and extra validation on records beyond the holder bound."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) copyAtTierH("); b=s.index("// looseProof142",a)
x=s[a:b]
needle="if h != nil {\n\t\t\tif h.proof == nil"
assert x.count(needle)==1
x=x.replace(needle,"if h != nil && loc.logical <= packProofScratchLimit {\n\t\t\tif h.proof == nil")
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
