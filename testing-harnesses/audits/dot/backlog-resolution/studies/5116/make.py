from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a='recLocks  map[string]chan struct{} // per record collection: one batch, fork or deletion at a time (section 16zz4)';assert s.count(a)==1;s=s.replace(a,a+'\n typedSummaries typedSummaryMemo // immutable fixed-width field aggregate cache')
a='// TypedRowChange is a row that two generations hold differently.';assert s.count(a)==1;s=s.replace(a,Path(__file__).with_name('summary.go.txt').read_text()+'\n'+a,1);Path(sys.argv[2]).write_text(s)
