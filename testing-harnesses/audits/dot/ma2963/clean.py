from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) agAppendHooksEach(")
b=s.index("\n}\n",a)+3
w=s[a:b]
m="\tx := &s.auth.ag\n\tfor len(frames) > 0 {"
assert w.count(m)==1
w=w.replace(m,"""	x := &s.auth.ag
	// The regroup callback consumes only a row count. agWrite uses its byte
	// buffer synchronously; apply copies locations into the index.
	var scratch []byte
	var rows []agEnt
	for len(frames) > 0 {""",1)
m="\t\tvar buf []byte\n\t\tvar ents []agEnt"
assert w.count(m)==1
w=w.replace(m,"""		buf, ents := scratch[:0], rows[:0]
		scratch, rows = nil,nil""",1)
m="""		if pub {
			fireTestHook(hookAuthAfterRename)
		}
	}"""
assert w.count(m)==1
w=w.replace(m,"""		if pub {
			fireTestHook(hookAuthAfterRename)
		}
		if synced != nil && len(frames) != 0 {
			if int64(cap(buf)) <= agTargetBytes+agTargetBytes/2 {scratch=buf}
			if cap(ents) <= 1<<15 {rows=ents}
		}
	}""",1)
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
