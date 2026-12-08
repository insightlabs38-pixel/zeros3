from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestLR306NativeSelectiveCold','TestLR308NativeMoveThreshold').replace('LR306_REVERSE','LR308_REVERSE').replace('LR306 family=','LR308 family=')
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('modes := []string{"raw", "selective-cold", "cold-reference"}','modes := []string{"raw", "min0", "min10", "min25", "min50", "raw-alias"}\n\t\t\tmins := map[string]int{"min0":0, "min10":10, "min25":25, "min50":50}')
edit('''					var applied RebalanceResult
					var elapsed time.Duration
					if m != "raw" {''','''					var applied RebalanceResult
					var remaining RebalanceResult
					var elapsed time.Duration
					min, apply := mins[m]
					if apply {''')
edit('''						if m == "cold-reference" {
							tierMustSet(t, dir, "current", "source", "", "cold")
						}
''','')
edit('rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true}', 'rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true, MinMisplacedPercent:min}')
edit('''					s, e := OpenStore(dir)
					mustOK(t, e)
					lr306VerifyContent''','''					if apply {
						remaining,e=tierRebalance(dir,rebalanceOptions{TargetBytes:4<<20, Compress:true})
						mustOK(t,e)
						if !remaining.LiveSetOK{t.Fatal("post-apply strict dry scan not healthy")}
					}
					s, e := OpenStore(dir)
					mustOK(t, e)
					lr306VerifyContent''')
edit('writtenB=%d moved=%d rewritten=%d', 'writtenB=%d moved=%d rewritten=%d minPct=%d deferred=%d remainingRecords=%d remainingLogical=%d')
edit('applied.BytesWritten, applied.PacksMoved, applied.PacksRewritten, applied.DictsKept', 'applied.BytesWritten, applied.PacksMoved, applied.PacksRewritten,min,applied.PacksDeferred,remaining.MisplacedChunks,remaining.MisplacedLogicalBytes, applied.DictsKept')
Path(sys.argv[2]).write_text(s)
