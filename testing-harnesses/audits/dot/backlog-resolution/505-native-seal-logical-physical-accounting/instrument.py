from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
# Restrict replacement to the exact two native routines; never modify owner.
a=src.index('func segBodyProof(');b=src.index('// fillSegmentSummary',a)
part=src[a:b]
old='if _, err := f.ReadAt(data, start); err != nil {'
new='if _, err := io505Read(f, "segment-body", f.Name(), data, start); err != nil {'
assert part.count(old)==1
src=src[:a]+part.replace(old,new)+src[b:]
a=src.index('func verifyPackStaged(');b=src.index('// Record runs of about verifyRunBytes',a)
part=src[a:b]
old='scanPackLayout(f, st.Size(), nil,'
new='scanPackLayout(io505Reader{f, "staged-layout", path}, st.Size(), nil,'
assert part.count(old)==1
part=part.replace(old,new)
old='if _, err := f.ReadAt(have, r.off); err != nil {'
new='if _, err := io505Read(f, "staged-fixed", path, have, r.off); err != nil {'
assert part.count(old)==1
src=src[:a]+part.replace(old,new)+src[b:]
Path(sys.argv[2]).write_text(src)
