from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p=s.index('\t// Chunk checks: newly live')
q=s.index('\n\tg.mu.Lock()\n\tif full {',p)
x=s[p:q]
i=x.index('\thint :=')
j=x.index('\n\tg.mu.RUnlock()\n\tif scan == nil',i)
old=x[i:j]
z='''	var check *digestTable
	var checkKeys [][32]byte
	var checkLens []int64
	if full && tr.chunks.len() == 0 && g.chunks.live == len(g.chunks.keys) {
		// All rows are already distinct and live. markLive holds the
		// maintenance serialization through both proof and refresh, so
		// no graph mutation can replace these read-only backing slices.
		checkKeys, checkLens = g.chunks.keys, g.chunks.lens
	} else {
'''+''.join('\t'+line+'\n' for line in old.replace("check := newDigestTable","check = newDigestTable").splitlines())+'''		checkKeys, checkLens = check.keys, check.lens
	}'''
x=(x[:i]+z+x[j:]).replace('s.checkChunksParallel(check, false)','s.checkChunkRowsParallel(checkKeys, checkLens, false)').replace('check.len()', 'len(checkKeys)')
s=s[:p]+x+s[q:]
a=s.index('\n\tg.mu.Lock()\n\tif full {\n\t\tg.packs = graphPackSet(st)',p)
e=s.index('\n\t} else {',a)
x=s[a:e].replace('check.keys','checkKeys').replace('check.lens','checkLens')
s=s[:a]+x+s[e:]
a=s.index('func (s *Store) checkChunksParallel(')
e=s.index('\n}',a)+2
x=s[a:e]
old='''func (s *Store) checkChunksParallel(tbl *digestTable, deep bool) []chunkFailure {
	n := tbl.len()'''
new='''func (s *Store) checkChunksParallel(tbl *digestTable, deep bool) []chunkFailure {
	return s.checkChunkRowsParallel(tbl.keys, tbl.lens, deep)
}

func (s *Store) checkChunkRowsParallel(keys [][32]byte, lengths []int64, deep bool) []chunkFailure {
	n := len(keys)'''
assert x.count(old)==1
x=x.replace(old,new).replace('tbl.keys[','keys[').replace('tbl.lens[','lengths[')
s=s[:a]+x+s[e:]
b.write_text(s)
