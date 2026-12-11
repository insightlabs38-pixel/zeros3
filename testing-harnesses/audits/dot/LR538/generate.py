from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) repack(rr reachabilityResult')
i=s.index('\tres.Selected = sel\n',a)
s=s[:i]+'''	if lr538PlanHook != nil {
		sel = lr538PlanHook(sel)
	}
'''+s[i:]
s=s[:a]+'// Test-only selection among the existing eligible and validated packs.\nvar lr538PlanHook func([]packUsage) []packUsage\n\n'+s[a:]
p.write_text(s)
