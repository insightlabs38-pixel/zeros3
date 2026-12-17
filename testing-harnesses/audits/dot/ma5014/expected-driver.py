#!/usr/bin/env python3
"""Reuse exactly the accepted MA5006 CLI fixture; add the expected output checks."""
from pathlib import Path
import sys
src=Path("ma5006/check.py").read_text()
a='if cap==1:assert len(after[0])>=len(before[0]),row'
b='''if cap==1:
                    assert after==before and row["packs_retired"]==0,row
                    assert row["bytes_written"]==0 and row["packs_written"]==0,row
                if cap==8 and epoch==0:
                    assert row["packs_retired"]==8 and row["packs_written"]==1,row
                    assert len(after[0])==len(before[0])-7,row'''
assert src.count(a)==1
compiled=compile(src.replace(a,b),"ma5006/check.py (candidate assertions)","exec")
exec(compiled,{"__name__":"__main__","__file__":str(Path("ma5006/check.py"))})
