from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace_in(fn,old,new):
 global s
 a=s.index('func '+fn+'(');b=s.find('\nfunc ',a+1);b=len(s) if b<0 else b
 part=s[a:b];assert part.count(old)==1,(fn,old,part.count(old));s=s[:a]+part.replace(old,new,1)+s[b:]
helper='''// packTargetMiB preserves every positive signed-byte target representable in
// the existing pack API. Reject before shifting or opening a store.
func packTargetMiB(n int64)(int64,error){
 if n<=0||n>math.MaxInt64>>20{return 0,fmt.Errorf("pack-size-mib must be positive and representable in bytes")}
 return n<<20,nil
}

'''
a=s.index('func runCompact(');s=s[:a]+helper+s[a:]
for fn,label in [('runCompact','compact'),('runRepack','repack'),('runTierRebalance','tier rebalance')]:
 old='fs.Parse(args)'
 new='''fs.Parse(args)
 targetBytes,sizeErr:=packTargetMiB(*sizeMiB)
 if sizeErr!=nil{fmt.Fprintf(os.Stderr,"zeros3: '''+label+''': %v\\n",sizeErr);os.Exit(2)}'''
 replace_in(fn,old,new)
 replace_in(fn,'TargetBytes: *sizeMiB << 20','TargetBytes: targetBytes')
# Extend existing unsigned reserve representability check to the third actual
# caller, and independently guard optimize's signed work budget.
old='if (sub == "optimize" || sub == "migrate") && *reserveMiB > math.MaxUint64>>20 {'
new='''if sub=="optimize"&&(*workMiB<0||*workMiB>math.MaxInt64>>20){
   log.Fatal("zeros3: authority: work-budget-mib must be nonnegative and representable in bytes")
 }
 if (sub == "optimize" || sub == "migrate" || sub=="rebase") && *reserveMiB > math.MaxUint64>>20 {'''
assert s.count(old)==1;s=s.replace(old,new)
Path(sys.argv[2]).write_text(s)
