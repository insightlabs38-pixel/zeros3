from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *consumeState) get(');j=s.index('\n}',i)+2;old=s[i:j]
new=old.replace('for _, id := range strings.Split(string(ids), "\\n") {','''// IDs are retained by both the map and the ordered slice. Count
	// ordinary non-tiny rows only for a bounded growth hint, and iterate
	// the owned string directly instead of allocating a split slice.
	owned := string(ids)
	if n := strings.Count(owned, "\\n") + 1; n > 16 && len(ids)/n >= 8 && len(s.order[i]) == 0 {
		hint := min(n, 4096)
		s.ids[i] = make(map[string]bool, hint)
		s.order[i] = make([]string, 0, hint)
	}
	for id := range strings.SplitSeq(owned, "\\n") {''',1)
assert old!=new
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"encoding/json";"fmt";"strings")\n'+old.replace('func (s *consumeState) get(', 'func (s *consumeState) stockGet2340(',1)+'\n')
