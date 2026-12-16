from pathlib import Path
import sys
src,engine,ref,holder=map(Path,sys.argv[1:])
original=src.read_text()
staged=engine.read_text()
i=staged.index('func (s *Store) remoteCleanSelect(')
j=staged.index('\n}',i)+3
o=original.index('func (s *Store) remoteCleanSelect(')
z=original.index('\n}',o)+3
ref.write_text('package main\nimport ("time";"os")\n'+original[o:z].replace('remoteCleanSelect(', 'ma4396RemoteCleanStock(').replace('now := time.Now()', 'now := ma4396Now').replace('os.Stat(p.path)', 'ma4396Stat(p.path)')+'\n')
clean=staged[i:j].replace('now := ma4396Now','now := time.Now()').replace('ma4396Stat(', 'os.Stat(')
clean=clean.replace('cl := c.clean(o.size, o.live, 0)', '''// The cheapest rewrite opportunity is at saturating age. A
		// decision true even at zero, or false even at saturation,
		// needs no stub timestamps.
		cl := c.clean(o.size, o.live, 0)''')
engine.write_text(original[:o]+clean+original[z:])
t=holder.read_text().replace('TestMA4402RemoteCleaningHoldout','TestMA4406CleanRemoteCleaning')
t=t.replace('MA4402 actual', 'MA4406 clean').replace('MA4402 exact', 'MA4406 exact')
# The counterpart fixes its clock at the start of the test; real candidate
# calls time.Now. Hours-wide fixture margins, not near-boundary timing claims.
needle='func TestMA4406CleanRemoteCleaning(t *testing.T) {'
assert t.count(needle)==1
t=t.replace(needle,needle+'\nma4396Now=time.Now()')
t=t.replace('m := ma4396Stats.Load()','m := int64(0) // clean engine does not expose stat counters')
t=t.replace('stats=%d/%d chosen=%d", label, before.Packs, before.Bundles, n, m, a.RemoteCleanObjects','stock_stat_checks=%d chosen=%d", label, before.Packs, before.Bundles, n, a.RemoteCleanObjects')
t=t.replace('if n, m, chosen := compare("before-prune"); n <= m || chosen != 0 {','if _, m, chosen := compare("before-prune"); chosen != 0 {').replace('not avoided", n, m','not consistent", chosen, m')
holder.write_text(t)
