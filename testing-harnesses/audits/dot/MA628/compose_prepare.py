import hashlib,pathlib,sys
raw=pathlib.Path(sys.argv[1]).read_bytes()
mode=sys.argv[3] if len(sys.argv)>3 else 'engine'
if mode=='engine':
 assert hashlib.sha256(raw).hexdigest()=='72ad4a76b95ae7e815bf71ca6b38a25654bf82ffce428a385dfdd9b8e6016e5d'
else:
 assert mode=='probe'
s=raw.decode()
i=s.index('\nfunc (s *Store) rebalance(')
j=s.index('\nfunc writeAmplification',i)
body=s[i:j]
def edit(a,b):
 global body
 assert body.count(a)==1,a
 body=body.replace(a,b)
if mode=='engine':
 edit('\tvar carryLive *liveSet\n\tflush :=','\tvar carryLive *liveSet\n\tmoved := false\n\tflush :=')
 edit('\tmoved := false\n\tfor _, step := range steps {','\tfor _, step := range steps {')
edit('\tvar pendingLive int64\n','\tvar pendingLive int64\n\tlastRewriteReloaded := false\n')
if mode=='engine':
 edit('''		if err := s.reloadPacks(); err != nil {
			return err
		}
		cur := s.packSnap()''','''		cur := s.packSnap()
		// A successful retirement refreshes the canonical resident locator.
		// Whole moves leave their old physical source indexed until a reload.
		if !lastRewriteReloaded || moved || locFixedPrefix(cur.levels) != 0 || s.locRunWork(cur) {
			if err := s.reloadPacks(); err != nil {
				return err
			}
			cur = s.packSnap()
		}''')
else:
 a=body.index('\t\tlr302Before.Add(1)')
 b=body.index('\n\t\tvar doomed',a)
 body=body[:a]+'''		cur := s.packSnap()
		if !lastRewriteReloaded || moved || locFixedPrefix(cur.levels) != 0 || s.locRunWork(cur) {
'''+''.join('\t'+line+'\n' for line in body[a:b].splitlines()[:-1])+'''			cur = s.packSnap()
		} else {
			lr302Skipped.Add(1)
		}'''+body[b:]
edit('\t\tres.PacksWritten += rep.PacksWritten', '''		// A no-deletion early return does not prove that carry reloaded.
		lastRewriteReloaded = rep.PacksDeleted != 0
		res.PacksWritten += rep.PacksWritten''')
s=s[:i]+body+s[j:]
pathlib.Path(sys.argv[2]).write_text(s)
