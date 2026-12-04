"""Retain the contextual index patch while shrinking scratch for sub-stripe packs."""
from pathlib import Path
import difflib,sys
base,first,out=map(Path,sys.argv[1:4])
a=base.read_text();t=first.read_text()
old='\tvar scratch [256 * packIndexEntrySize]byte'
assert t.count(old)==1
t=t.replace(old,'\tscratch := make([]byte, min(len(b.entries), 256)*packIndexEntrySize)')
out.parent.mkdir(parents=True,exist_ok=True)
out.write_text(''.join(difflib.unified_diff(a.splitlines(keepends=True),t.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))
