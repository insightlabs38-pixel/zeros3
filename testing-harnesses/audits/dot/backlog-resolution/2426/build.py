import sys,difflib
from pathlib import Path
base=Path(sys.argv[1]);src=base.read_text();d=Path(__file__).parent
old=src
needle='const recoveryUsage = '
assert src.count(needle)==1
src=src.replace(needle,(d/'selection.go.txt').read_text()+'\n'+needle)
src=src.replace('  discard -store NEW     remove what a run that did not finish left in NEW.recovering`','  select -plan PLAN -budget-bytes N [-activation-bytes N] ARCHIVE...  estimate catalog coverage under a dependency-closed cost budget\n  discard -store NEW     remove what a run that did not finish left in NEW.recovering`',1)
needle='unprotected := f.Bool("unprotected", false, "")\n\tvar domains, protect stringsFlag'
assert src.count(needle)==1
src=src.replace(needle,'unprotected := f.Bool("unprotected", false, "")\n\tbudget := f.Int64("budget-bytes", -1, "")\n\tactivation := f.Int64("activation-bytes", 0, "")\n\tvar domains, protect stringsFlag',1)
needle='\tcase "discard":\n\t\tif *dir == "" || *plan != "" || f.NArg() > 0 {'
assert src.count(needle)==1
src=src.replace(needle,'''	case "select":
		if *plan=="" || *dir!="" || *out!="" || *budget<0 || *activation<0 || len(domains)>0 || len(protect)>0 || *unprotected {usage()}
		p,err:=readRecoveryPlan(*plan)
		fail(err)
		r,err:=recoverySelect(p,f.Args(),*budget,*activation)
		fail(err)
		volPrint(r)
'''+needle,1)
Path(sys.argv[2]).write_text(src)
