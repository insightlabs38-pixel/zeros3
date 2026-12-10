from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func openStoreLocked(")
b=s.index("\nfunc (s *Store) finishOpen",a)
u=s[a:b]
def change(old,new):
    global u
    assert u.count(old)==1,old
    u=u.replace(old,new,1)
u="var ma716OpenPhase func(string,time.Duration)\n\n"+u
change("\tj, applyErr, err := openJournalOpts(journalPath, opts)", "\tphase715 := time.Now()\n\tj, applyErr, err := openJournalOpts(journalPath, opts)")
change("\ts.ns.endBulk()\n", "\ts.ns.endBulk()\n if ma716OpenPhase!=nil {ma716OpenPhase(\"journal\",time.Since(phase715))}\n")
change("\t\tif err := s.loadSegmentsReadOnly(); err != nil {", "\t\tphase715=time.Now()\n segErr715:=s.loadSegmentsReadOnly()\n if ma716OpenPhase!=nil {ma716OpenPhase(\"segments_and_packs\",time.Since(phase715))}\n if err:=segErr715;err!=nil {")
Path(sys.argv[2]).write_text(s[:a]+u+s[b:])
