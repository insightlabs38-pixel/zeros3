from pathlib import Path
import difflib
base=Path('/workspace/scratch/59970b1bf780/zs-2604-src/zeros3.go').read_text()
s=base
def replace(old,new):
 global s
 assert s.count(old)==1, (old,s.count(old))
 s=s.replace(old,new,1)
replace('JournalSeq uint64           `json:"journal_seq"`\n\tSettings   RecoverySettings','JournalSeq uint64           `json:"journal_seq"`\n\tSourceCut string `json:"source_cut,omitempty"`\n\tDecidedRoots *DecidedRootReport `json:"decided_roots,omitempty"`\n\tSettings   RecoverySettings')
replace('want := p.Sum\n\tif _, err := p.seal(); err != nil {','if err:=p.checkDecidedReceipt();err!=nil{return nil,err}\n\twant := p.Sum\n\tif _, err := p.seal(); err != nil {')
replace('func recoveryTierPolicy(p tierPolicy)',Path('studies/2608/plan.go.part').read_text()+'\nfunc recoveryTierPolicy(p tierPolicy)')
replace('  run -plan PLAN -store NEW {ARCHIVE...','  decided-plan -store DIR -out PLAN  inventory an offline validated cut plus durable decided roots; no source coverage\n  run -plan PLAN -store NEW {ARCHIVE...')
old='switch args[0] {\n\tcase "plan":\n\t\tif *dir == "" || *out == "" || *plan != "" {'
new='''switch args[0] {
 case "decided-plan":
  if *dir=="" || *out=="" || *plan!="" || f.NArg()!=0 || len(domains)!=0 || len(protect)!=0 || *unprotected {usage()}
  fail(writeDecidedRecoveryPlan(*dir,*out))
 case "plan":
  if *dir == "" || *out == "" || *plan != "" {'''
replace(old,new)
replace('func runRecoveryCmd(args []string) {','''func writeDecidedRecoveryPlan(dir,out string) error {
 v,err:=OpenDecidedRootView(dir)
 if err!=nil{return err}
 defer v.Close()
 target,err:=decidedPlanDestination(dir,out)
 if err!=nil{return err}
 p,err:=v.Plan()
 if err!=nil{return err}
 b,err:=p.seal()
 if err!=nil{return err}
 if err=writeFileDurable(filepath.Dir(target),target,append(b,'\\n'));err!=nil{return err}
 volPrint(struct{Plan string `json:"plan_sha256"`; Roots int `json:"roots"`; Uncovered []string `json:"uncovered,omitempty"`}{p.Sum,len(p.Roots),p.Uncovered})
 return nil
}

func runRecoveryCmd(args []string) {''')
Path('studies/2608/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
