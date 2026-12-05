"""Make optimizer-side representation enumeration explicit instead of scaling a float sentinel."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
    global s
    assert s.count(old)==1,(s.count(old),old)
    s=s.replace(old,new,1)
one("	dryRep       bool // planning: representation candidates are built in memory, not staged (B7)",
    "	dryRep       bool // planning: representation candidates are built in memory, not staged (B7)\n	enumerateRep bool // optimizer decides among valid candidates; do not apply the migration price gate")
old="		bound = int64(float64(bound) * (1 - m.pol.MinSaving))"
one(old,"""		if !m.enumerateRep {
"""+old+"\n\t\t}")
one("if len(members) > authRepAbandonMin && len(built) >= m.pol.MinRepGroup && k+1 < len(members) {",
    "if !m.enumerateRep && len(members) > authRepAbandonMin && len(built) >= m.pol.MinRepGroup && k+1 < len(members) {")
one('''			builtBound := int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))
			bound = min(bound, builtBound)''','''			if !m.enumerateRep {
				builtBound := int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))
				bound = min(bound, builtBound)
			}''')
one("Admitted: !abandoned && union <= bound, Abandoned: abandoned",
    "Admitted: !abandoned && (m.enumerateRep || union <= bound), Abandoned: abandoned")
one("		if abandoned || union > bound {","		if !info.Admitted {")
one("	m.pol.MinSaving = -1e9 // build every candidate: the graph, not the group rule, prices them",
    "	wasEnumerating := m.enumerateRep\n\tm.enumerateRep = true // the graph, not migration's standalone price gate, decides\n\tdefer func() { m.enumerateRep = wasEnumerating }()")
b.write_text(s)
