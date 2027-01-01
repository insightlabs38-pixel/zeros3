from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='  merge ID FROM [-gen N] [-base ID@N] [-prefer ours|theirs] [-resolve FILE] [-expect N] [-plan] [-note TEXT]'
assert s.count(old)==1
s=s.replace(old,old.replace(' [-resolve FILE]',' [-resolve FILE] [-independent-fields IDS]')+'\n                                    independent-fields: comma-separated non-key field IDs, identical typed schemas, no -prefer',1)
old='\tplan := f.Bool("plan", false, "merge: only say what it would do")'
assert s.count(old)==1
s=s.replace(old,old+'\n\tindependent := f.String("independent-fields", "", "merge: comma-separated independent typed field IDs")',1)
old='\targ := recordsArgs(f, args[1:])\n\tif len(arg) < n || cmd == "retain"'
assert s.count(old)==1
s=s.replace(old,'\targ := recordsArgs(f, args[1:])\n\tif *independent != "" && cmd != "merge" { recordsFail(fmt.Errorf("%w: independent-fields is a merge option", errRecords)) }\n\tif len(arg) < n || cmd == "retain"',1)
old='\t\tm := RecordsMergeRequest{From: RecordsAt{ID: arg[1], Generation: *gen}, Expect: *expect, Prefer: *prefer, Plan: *plan, Note: *note}'
assert s.count(old)==1
s=s.replace(old,old+'''\n		if *independent != "" {
			for _, val := range strings.Split(*independent,",") {
				id,err := strconv.ParseUint(strings.TrimSpace(val),10,32)
				if err != nil || id == 0 {
					recordsFail(fmt.Errorf("%w: independent-fields needs nonzero uint32 field IDs",errRecords))
				}
				m.IndependentFields = append(m.IndependentFields,uint32(id))
			}
		}''',1)
p.write_text(s)
