from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
b=(q/'ma1317/src/zeros3.go').read_text()
s=b
def swap(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
swap("""	if dec.More() || len(p.Entries) == 0 {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {""","""	if dec.More() {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	return p, validatePruneHistoryEntries(p)
}

func validatePruneHistoryEntries(p journalPruneHistoryPayload) error {
    if len(p.Entries)==0 {
        return errors.New("prune-history: trailing data or no entries")
    }
	for _, e := range p.Entries {""")
i=s.index('func validatePruneHistoryEntries(')
j=s.index('// removeHistoryLocked',i)
v=s[i:j].replace('return p, errors.New','return errors.New').replace('return p, fmt.Errorf','return fmt.Errorf').replace('return p, nil','return nil')
# The wire parser is now the replay and legacy-normalization path.
v+='''// resolveGeneratedPruneFrame reuses in-process values if they have the
// same valid form as replay. An invalid generated value goes through the
// normal parser: JSON may normalize legacy non-UTF-8 names or IDs.
func resolveGeneratedPruneFrame(p journalPruneHistoryPayload,payload []byte)(journalPruneHistoryPayload,error){
    if e:=validatePruneHistoryEntries(p);e!=nil{return parsePruneHistoryPayload(payload)}
    return p,nil
}

'''
s=s[:i]+v+s[j:]
swap('func visitPruneFramesBorrowed(vs []historyPruneVersion, target int, use func([]byte) error) error {',
'func visitPruneFramesBorrowed(vs []historyPruneVersion, target int, use func(journalPruneHistoryPayload, []byte) error) error {')
swap('return use(encoded[: len(encoded)-1 : len(encoded)-1])','return use(frame, encoded[: len(encoded)-1 : len(encoded)-1])')
swap('visitPruneFramesBorrowed(res.Versions, frameTarget, func(payload []byte) error {','visitPruneFramesBorrowed(res.Versions, frameTarget, func(frame journalPruneHistoryPayload,payload []byte) error {')
i=s.index('func (s *Store) applyHistoryPrune(')
j=s.index('// applyPruneFrame resolves',i)
a=s[i:j]
assert a.count('parsePruneHistoryPayload(payload)')==1
s=s[:i]+a.replace('parsePruneHistoryPayload(payload)','resolveGeneratedPruneFrame(frame,payload)')+s[j:]
swap("// parsePruneHistoryPayload validates a prune frame's structure. Live code\n// calls it before appending so a frame replay would reject is never\n// journaled; replay calls it so a malformed frame is journal corruption.","// parsePruneHistoryPayload validates a prune frame's wire form during\n// replay or when generated values require JSON normalization.")
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1317/src/ma1317_test.go').read_text().replace('MA1317BorrowedFrameRestore','MA1326TypedFrameRestore').replace('ma1317PreviousApply','ma1326PreviousApply')
i=t.index('func (s *Store) ma1326PreviousApply(')
j=t.index('func TestMA1326TypedFrameRestore(',i)
a=b.index('func (s *Store) applyHistoryPrune(')
z=b.index('// applyPruneFrame resolves',a)
t=t[:i]+b[a:z].replace('func (s *Store) applyHistoryPrune(', 'func (s *Store) ma1326PreviousApply(',1).replace('visitPruneFramesBorrowed(res.Versions, frameTarget, func(payload []byte) error {', 'visitPruneFramesBorrowed(res.Versions, frameTarget, func(_ journalPruneHistoryPayload,payload []byte) error {')+t[j:]
t=t.replace('"runtime"','"runtime"\n"strings"\n"bytes"')
f=(q/'ma1320/src/ma1320_trial_test.go').read_text()
a=f.index('func TestMA1320TypedFrameEquivalence(')
z=f.index('func ma1320VisitTypedFrames(',a)
t+='\n'+f[a:z].replace('MA1320','MA1326').replace('ma1320ValidateGenerated','resolveGeneratedPruneFrame').replace('ma1320VisitTypedFrames','visitPruneFramesBorrowed')
(p/'src/ma1326_test.go').write_text(t)
