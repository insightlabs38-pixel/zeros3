import hashlib,pathlib,sys
a=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(a).hexdigest()=='9d83faaa1d22e510da8dbac625d47932b92b46085b478292aca2457ba0e3e75e'
s=a.decode()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('\tvar pending []packKey\n\tvar pendingLive int64\n','\tvar pending []packKey\n\tvar pendingLive int64\n\tvar carryLive *liveSet\n')
edit('''		if err := s.replacePacksTo(doomed, rr.live(), dest, opt.TargetBytes, packEncoding{Compress: opt.Compress}, &rep); err != nil {
			return err
		}''','''		if len(doomed) != 0 {
			// Liveness is fixed for this exclusive apply; only pack locations change.
			if carryLive == nil {
				carryLive = rr.liveSet()
			}
			if err := s.replacePacksToLive(doomed, carryLive, dest, opt.TargetBytes, packEncoding{Compress: opt.Compress}, &rep); err != nil {
				return err
			}
		}''')
pathlib.Path(sys.argv[2]).write_text(s)
