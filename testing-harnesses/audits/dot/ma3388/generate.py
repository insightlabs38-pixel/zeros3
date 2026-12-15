from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='// nsConsolidateAt starts a background consolidation'
assert s.count(p)==1
s=s.replace(p,'var ma3388RecheckDebt atomic.Bool\n\n'+p)
i=s.index('func (s *Store) nsConsolidateAt(')
j=s.index('// nsDebtDue reports',i)
v=s[i:j]
before='''			s.ns.retryAfter = time.Now().Add(30 * time.Second)
		}
		s.mu.Unlock()'''
after='''			s.ns.retryAfter = time.Now().Add(30 * time.Second)
		} else if ma3388RecheckDebt.Load() && s.nsDebtDue() {
            // Mutations during the build could observe busy and contribute
            // enough uncovered bytes for another generation. Re-check only
            // after the new bound publishes; existing close/retry rules apply.
            s.nsMaybeConsolidate()
		}
		s.mu.Unlock()'''
assert v.count(before)==1
b.write_text(s[:i]+v.replace(before,after)+s[j:])
