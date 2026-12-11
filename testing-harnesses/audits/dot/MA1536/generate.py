from pathlib import Path
r=Path(__file__).resolve().parent
src=(r.parent/'ma1530'/'src'/'planner.go').read_text()
a=src.index('func planSlab(')
b=src.index('\n\tif len(cands)',a) if '\n\tif len(cands)' in src[a:] else src.index('\n    if len(cands)',a)
sig='func planSlabSorted(cands []offloadMember,opt RemoteOffloadOptions) [][]offloadMember {'
src=src[:b]+'\n\treturn planSlabSorted(cands,opt)\n}\n\n'+sig+src[b:]
(r/'src'/'planner.go').write_text(src)
