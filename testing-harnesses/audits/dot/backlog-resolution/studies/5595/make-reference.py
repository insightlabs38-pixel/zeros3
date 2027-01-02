from pathlib import Path
a=Path('owner263/zeros3.go').read_text()
a=a[a.index('func scanJournalGroups('):a.index('func openGroupedJournal(')]
t=a.replace('func scanJournalGroups(', 'func scan5595(').replace('group = make([]byte, 0, size)','group = make([]byte, 0, growth5595(cap(group), size))')
assert a!=t and t.count('growth5595')==1
Path('studies/5595/generated_test.go').write_text('package main\nimport("bytes";"errors";"fmt";"cmp";"io")\n'+t)
