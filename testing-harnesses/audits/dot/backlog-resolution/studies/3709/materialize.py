import pathlib,sys
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func scanJournalGroups(');b=s.index('\nfunc openGroupedJournal(',a);f=s[a:b]
f=f.replace('func scanJournalGroups(','func scanJournalGroupsGrow3709(',1).replace('group = make([]byte, 0, size)','group = make([]byte, 0, max(size,min(maxJournalGroup,cap(group)+cap(group)/2)))',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("bytes";"io";"cmp";"errors";"fmt")\n'+f)
