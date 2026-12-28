from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('''	activateJournal := research.binary || research.multipartPages || research.multipartAdopt
	activateFormat := activateJournal || research.snapshotPages''','''	activateJournal := research.binary
	activateFormat := activateJournal || research.multipartPages || research.multipartAdopt || research.snapshotPages''')
rep('''	if research.multipartPages {
		if err := s.enableMultipartPages(); err != nil {''','''	if (research.multipartPages || research.multipartAdopt) && s.journal.group == nil {
		// Older readers know the original multipart markers but required J2.
		// Fence the newly permitted J1 combination before any such frame.
		if err := s.ensureFeature(multipartJ1Feature); err != nil {
			s.Close()
			return nil, err
		}
	}
	if research.multipartPages {
		if err := s.enableMultipartPages(); err != nil {''')
rep('''const multipartAdoptFeature = "multipartadopt"''','''const multipartAdoptFeature = "multipartadopt"
const multipartJ1Feature = "multipartj1" // pages/frontier proofs may occur in J1 frames''')
rep('''!slices.Contains(format.Features, journalPartPagesFeature) || !slices.Contains(format.Features, journalGroupFeature)''','''!slices.Contains(format.Features, journalPartPagesFeature) ||
		(!slices.Contains(format.Features, journalGroupFeature) && !slices.Contains(format.Features, multipartJ1Feature))''')
rep('''!slices.Contains(f.Features, multipartAdoptFeature) || !slices.Contains(f.Features, journalGroupFeature)''','''!slices.Contains(f.Features, multipartAdoptFeature) ||
		(!slices.Contains(f.Features, journalGroupFeature) && !slices.Contains(f.Features, multipartJ1Feature))''')
rep('x != journalPartPagesFeature && x != multipartAdoptFeature && x != snapshotPagesFeature','x != journalPartPagesFeature && x != multipartAdoptFeature && x != multipartJ1Feature && x != snapshotPagesFeature')
p.write_text(s)
