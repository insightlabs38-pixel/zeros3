from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='var ma2906SkipSpotless atomic.Bool\n\n'
assert s.count(k)==1
s=s.replace(k,'',1)
k='ma2906SkipSpotless.Load() && '
assert s.count(k)==1
s=s.replace(k,'',1)
s=s.replace('ma2906Frames','frameBytes').replace('ma2906HasTomb','hasTomb')
assert 'ma2906' not in s
s=s.replace('frameBytes int64','frameBytes int64 // indexed record and tomb frame bytes, excluding the seal')
k='\thasTomb bool'
assert s.count(k)==1
s=s.replace('\n'+k,'',1)
a=s.index('type agGroup struct')
b=s.index('// agLog is the derived index',a)
group=s[a:b]
k='\tsealed  bool'
assert group.count(k)==1
s=s[:a]+group.replace(k,k+'\n\thasTomb bool // keep existing compaction policy for groups containing tombs',1)+s[b:]
k='\t\tif g.frameBytes > 0 && g.live == g.frameBytes && !g.hasTomb {'
assert s.count(k)==1
s=s.replace(k,'''		// Seal metadata is not reclaimable by copying every record into another group.
		// Preserve the ordinary threshold if there is any stale data or tomb work.
'''+k,1)
Path(sys.argv[2]).write_text(s)
