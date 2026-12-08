from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(p).hexdigest()=='e293f781077aeea7df76a1927100c5c8a52db79b718cce813a9c43a8b17a5c43'
s=p.decode()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('type packEncoding struct {','type packEncoding struct {\n\tkeepHotRaw307 bool // audit-only experiment; default false')
edit('type rebalanceOptions struct {','type rebalanceOptions struct {\n\tkeepHotRaw307 bool // audit-only seam; not a public option')
edit('''dest, opt.TargetBytes, packEncoding{Compress: opt.Compress}, &rep''','''dest, opt.TargetBytes, packEncoding{Compress: opt.Compress, keepHotRaw307: opt.keepHotRaw307}, &rep''')
a=s.index('\nfunc (s *Store) carryLivePacksOnce(')
b=s.index('\nfunc ',a+1)
body=s[a:b]
def here(a,b):
 global body
 assert body.count(a)==1,a
 body=body.replace(a,b)
here('''	for _, pl := range plans {
		for _, batch := range pl.batches {''','''	for _, pl := range plans {
		writer := comp
		if enc.keepHotRaw307 && dest != nil && pl.t == tierHot {
			writer = nil
		}
		for _, batch := range pl.batches {''')
here('''abort, comp, stageRemaining, enc.checkpoint, &hash)''','''abort, writer, stageRemaining, enc.checkpoint, &hash)''')
here('''len(comp.packChunkEntries(entries)), hash: hash''','''len(writer.packChunkEntries(entries)), hash: hash''')
s=s[:a]+body+s[b:]
Path(sys.argv[2]).write_text(s)
