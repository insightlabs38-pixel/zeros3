from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) nsFreeze(');j=s.index('// nsConsolidate folds',i)
v=s[i:j]
p='''		j.mu.Lock()
		off, seq := j.writeOffset, j.nextSeq-1
		j.mu.Unlock()
		crc, err := journalLastCRC(j.log, off)'''
assert v.count(p)==1
v=v.replace(p,'''		j.mu.Lock()
		off, seq, poisoned := j.writeOffset, j.nextSeq-1, j.poisoned
		j.mu.Unlock()
        if poisoned != nil {
            // This cursor can include a unit whose durability outcome must
            // be resolved by reopen, not a namespace state we may attest.
            return nil, fmt.Errorf("namespace checkpoint: journal unavailable: %w", poisoned)
        }
		crc, err := journalLastCRC(j.log, off)''')
b.write_text(s[:i]+v+s[j:])
