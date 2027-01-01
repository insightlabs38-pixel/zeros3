from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();old='recLocks  map[string]chan struct{} // per record collection: one batch, fork or deletion at a time (section 16zz4)'
assert s.count(old)==1
s=s.replace(old,old+'\n\ttypedCounts typedCountMemo // derived immutable record-node counts, lazy',1)
old='// TypedRowChange is a row that two generations hold differently.'
assert s.count(old)==1
p.write_text(s.replace(old,Path(__file__).with_name('implementation.go.txt').read_text()+old,1))
