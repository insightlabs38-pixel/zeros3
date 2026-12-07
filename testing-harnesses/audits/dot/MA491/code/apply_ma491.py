#!/usr/bin/env python3
"""Apply segment storage union without touching the hard-linked parent input."""
import re
import sys
from pathlib import Path

p=Path(sys.argv[1])
s=p.read_text()
def content(source):
    for a,b in ((r'\bs\.Hdr\b','s.Bytes'),(r'\bs\.Frame\b','s.Bytes')):
        source=re.sub(a,b,source)
    return source
def section(start,end,edit):
    global s
    a,e=s.index(start),s.index(end,s.index(start)+len(start))
    s=s[:a]+edit(s[a:e])+s[e:]
section('func (d *repPQdecoder) page(','func repPQEncode',
        lambda b: content(b).replace('d.fetch(s.Member, s.Len)','d.fetch(s.Member, s.Total)'))
section('func repPQEncode','func repPQcorrupt', lambda b:
        b.replace('repPQSeg{Kind: repPQSegFrame, Frame:', 'repPQSeg{Kind: repPQSegFrame, Bytes:').
        replace('repPQSegFrameComp, Member: m, Len: s.Len','repPQSegFrameComp, Member: m, Total: s.Len').
        replace('repPQSeg{Col: ci, Hdr:', 'repPQSeg{Col: ci, Bytes:').
        replace('repPQSeg{Kind: repPQSegOpaque, Hdr:', 'repPQSeg{Kind: repPQSegOpaque, Bytes:'))
section('type repPQSeg struct {','\n}',lambda b: re.sub(
    r'^\t(?:Len|Hdr)\s+.*\n','', re.sub(r'^\tFrame\s+.*$', '\tBytes []byte // inline frame (SegFrame) or raw page header (SegOpaque/Data/Dict)',b,flags=re.M),flags=re.M
).replace('// derived by ParseRecipe (never serialized)','// Derived by ParseRecipe. Total holds the declared length while writing SegFrameComp.'))
section('func (r *repPQRecipe) Marshal','func repPQParseRecipe',lambda b: content(b).replace('uint64(s.Len)','uint64(s.Total)'))
section('func repPQparseRecipeParts','func repPQappendUv',lambda b: content(b).replace(
    's.Len = int64(r.uv(1 << 40))\n\t\t\ts.Total = s.Len','s.Total = int64(r.uv(1 << 40))'))
assert s.count('Bytes []byte // inline frame')==1 and s.count('d.fetch(s.Member, s.Total)')==1
assert s.count('s.Total = int64(r.uv(1 << 40))')==1
assert s.count('repPQSegFrameComp, Member: m, Total: s.Len')==1
tmp=p.with_suffix('.safe-copy')
tmp.write_text(s)
tmp.replace(p)
