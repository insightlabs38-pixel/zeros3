#!/usr/bin/env python3
"""Count native encodes in a temporary test copy, never in the candidate patch."""
import sys
from pathlib import Path
src=Path(sys.argv[1]).read_text()
a=src.index("func ncNumcoreEncode(")
b=src.index("\n",a)
if not src[a:b].endswith("{"):raise RuntimeError("unexpected encoder signature")
src=src[:b]+"\n\tma79Encodes.Add(1)"+src[b:]
Path(sys.argv[2]).write_text(src)
