from pathlib import Path
s=Path('base.go.txt').read_text()
i=s.index('func inspectJournal(')
j=s.index('type journalCursor struct',i)
part=s[i:j].replace('func inspectJournal(','func ma26Stock_inspectJournal(',1)
Path('oracle_test.go').write_text('package main\nimport ("crypto/sha256";"encoding/hex";"errors";"fmt";"io";"os";"path/filepath";"slices")\n'+part)
