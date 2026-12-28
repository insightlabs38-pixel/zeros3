from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a));s=s.replace(a,b)
replace('Status string   `json:"status,omitempty"`\n\tscope  optScope', 'Status string   `json:"status,omitempty"`\n Outcome string `json:"outcome,omitempty"` // actual authority publication, retirement, or no transition\n\tscope  optScope')
replace('Changes   int        `json:"changes"`\n\tApplied', 'Changes   int        `json:"changes"` // planned choices, including equivalent selections\n Unchanged int `json:"unchanged,omitempty"` // completed without publishing or retiring the selected record\n\tApplied')
replace('Applied          int              `json:"applied"`\n\tBridges', 'Applied          int              `json:"applied"`\n Unchanged int `json:"unchanged,omitempty"` // done without publishing or retiring the selected record\n\tBridges')
replace('rep.Waiting, rep.PackHeld = or.Waiting, or.PackHeld','rep.Waiting, rep.PackHeld,rep.Unchanged = or.Waiting, or.PackHeld,or.Unchanged')
replace('setStatus := func(v int32, st string) {','setStatus := func(v int32, st string, outcome ...string) {')
replace('rep.Changes[k].Status = st','rep.Changes[k].Status = st\n if len(outcome)>0{rep.Changes[k].Outcome=outcome[0]}')
replace('if recs[nd.sha] == nil {\n\t\t\t\tsetStatus(v, "done")','if recs[nd.sha] == nil {\n\t\t\t\tsetStatus(v, "done","already-cdc")')
replace('if recs[nd.sha].Form == authFormPin {\n\t\t\t\tsetStatus(v, "done")','if recs[nd.sha].Form == authFormPin {\n\t\t\t\tsetStatus(v, "done","retained-pin")')
replace('default:\n\t\t\tsetStatus(v, "done")','default:\n\t\t\tsetStatus(v, "done","unchanged-option")')
replace('rep.Applied++\n\t\tsetStatus(v, "done")','rep.Applied++\n\t\tsetStatus(v, "done","published")')
replace('delete(recs, nd.sha)\n\t\trep.Retired++\n\t}\n\treturn nil\n}\n\n// deadBlockers', '''delete(recs, nd.sha)
        rep.Retired++
        // Status remains the scheduler's original done/failed/waits receipt.
        // The record can retire even after the run left an existing pin in place.
        hx:=hex.EncodeToString(nd.sha[:])
        for k:= range rep.Changes{if rep.Changes[k].SHA==hx{
            if rep.Changes[k].Outcome=="published"{rep.Changes[k].Outcome="published-and-retired"}else{rep.Changes[k].Outcome="retired"}
        }}
    }
    for _,ch:=range rep.Changes{switch ch.Outcome{case "already-cdc","retained-pin","unchanged-option":rep.Unchanged++}}
    return nil
}

// deadBlockers''')
p.write_text(s)
