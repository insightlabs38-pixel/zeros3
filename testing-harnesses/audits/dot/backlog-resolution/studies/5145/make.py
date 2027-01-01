from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a));s=s.replace(a,b)
a='func planPackBatches(cands []compactCandidate, target, min int64)'
helper='''// The packing planners work in nonnegative signed-byte counts. Saturate
// derived upper bounds rather than making an otherwise representable target
// wrap negative or artificially limiting its configured range.
func packBudgetAdd(a,b int64)int64{
 if b>math.MaxInt64-a{return math.MaxInt64};return a+b
}
func packBudgetMul(a,b int64)int64{
 if a==0||b==0{return 0};if a>math.MaxInt64/b{return math.MaxInt64};return a*b
}
func packCeilCount(n,d int64)int64{
 q:=n/d;if n%d!=0{q++};return q
}

'''
sub(a,helper+a)
sub('curBytes += c.size + packRecordHeaderSize','curBytes = packBudgetAdd(curBytes,packBudgetAdd(c.size,packRecordHeaderSize))')
sub('res.PacksWritten = int((res.BytesWritten + opt.TargetBytes - 1) / opt.TargetBytes)','res.PacksWritten = int(packCeilCount(res.BytesWritten,opt.TargetBytes))')
sub('2*opt.TargetBytes) // a family becomes a pack of its own (relatedRecords)','packBudgetMul(opt.TargetBytes,2)) // a family becomes a pack of its own (relatedRecords)')
sub('room: 2 * opt.TargetBytes, bytes: bytes','room: packBudgetMul(opt.TargetBytes,2), bytes: bytes')
sub('maxBytes := target * int64(max(opt.MaxSourcePacks, 1))','maxBytes := packBudgetMul(target,int64(max(opt.MaxSourcePacks,1)))')
Path(sys.argv[2]).write_text(s)
