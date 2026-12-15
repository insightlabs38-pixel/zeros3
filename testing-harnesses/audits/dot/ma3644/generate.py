from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3630/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func ma3624ProjectHistory(')
j=s.index('func ma3630ProjectInto(',i)
s=s[:i]+s[j:]
s=s.replace('var ma3630Project atomic.Bool\n\n','',1)
s=s.replace('if ma3630Project.Load() && opt.Key==""','if opt.Key==""',1)
s=s.replace('ma3630PinnedPlan','planPruneHistoryView').replace('ma3630ProjectInto','projectPruneHistoryInto').replace('ma3624StockHistory','projectUnorderedPruneHistory')
assert 'ma3624' not in s and 'ma3630' not in s
b.write_text(s)
