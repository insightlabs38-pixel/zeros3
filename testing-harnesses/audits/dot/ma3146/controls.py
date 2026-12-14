from pathlib import Path
import sys
out=Path(sys.argv[1])
out.mkdir(parents=True,exist_ok=True)
s=Path('ma3136/holdout_test.go').read_text()
s=s.replace('MA3136','MA3146').replace('ma3127Drop.Store(false)','').replace('ma3127Drop.Store(true)','').replace('defer \n','')
s=s.replace('if got+y != 0 || !match {','if a+x+got+y != 0 || !match {')
assert 'ma3127Drop' not in s
(out/'audit_holdout_test.go').write_text(s)
s=Path('ma3127/lifetime_test.go').read_text()
s=s[:s.index('func TestMA3127TransientBoundary')].replace('"fmt"','').replace('"testing"','')
(out/'audit_counter_test.go').write_text(s)
