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
src=src.replace(a,b)
def one(old,new):
    global src
    assert src.count(old)==1,old
    src=src.replace(old,new)
one("def serve(root,cap=None):","def serve(root,cap=None,stage=0):")
one('    with tempfile.TemporaryFile(dir=stores) as log:',
    '    if stage: cmd+=["-maintenance-max-stage-mib",str(stage)]\n    with tempfile.TemporaryFile(dir=stores) as log:')
one("for cap in (1,8):","for cap in (1,8,101):")
one("with serve(case,cap) as port:","with serve(case,1 if cap==101 else cap,1 if cap==101 else 0) as port:")
one("row.update(cap=cap,epoch=epoch,","row.update(cap=1 if cap==101 else cap,stage_mib=1 if cap==101 else 0,epoch=epoch,")
one('                if cap==8 and epoch==0:',
    '                if cap==101:\n                    assert after==before and row["packs_retired"]==0,row\n                    assert row["bytes_written"]>0 and row["packs_written"]==1,row\n                if cap==8 and epoch==0:')
compiled=compile(src,"ma5006/check.py (candidate assertions)","exec")
exec(compiled,{"__name__":"__main__","__file__":str(Path("ma5006/check.py"))})
