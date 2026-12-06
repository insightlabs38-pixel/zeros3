"""Replace the phase planner's full slot walk with verified descriptor samples."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index("func repCLPlanDirLife")
j=s.index("\n}\n",i)
q=s[i:j]
old='''	for i := range slots {
		s := &slots[i]
		if s.Sp == repCLSpLayout {
			continue
		}
		if int(s.Table) >= len(phase) || s.Stream >= repCLNumStreams {
			return nil
		}
		n := phase[s.Table][s.Stream]
		if s.Stream == repCLStG1 {
			n = g1
		}
		if s.Stream == repCLStR {
			n = rp
		}
		if n == 0 || !record(s, n, s.Stream >= repCLStG1) {
			return nil
		}
	}'''
assert q.count(old)==1
q=q.replace(old,'''	meta := func(s *repCLSlot) bool {
		if s.Sp==repCLSpLayout {return true}
		if int(s.Table)>=len(phase)||s.Stream>=repCLNumStreams {return false}
		n:=phase[s.Table][s.Stream]
		if s.Stream==repCLStG1 {n=g1}
		if s.Stream==repCLStR {n=rp}
		return n!=0 && record(s,n,s.Stream>=repCLStG1)
	}
	if repCLorderedCompactTables(c.F) {
		start:=0
		for t,tb:=range c.F.Tables {
			if tb.Rows==0 {continue}
			stride:=0
			for _, d:=range repCLschema[t] {
				if d.K!=repCLKConst {stride++}
			}
			stop:=start+int(tb.Rows)*stride
			if stop>len(slots) {return nil}
			for j:=0;j<stride;j++ {
				s:=&slots[start+j]
				if int(s.Table)!=t || s.Row!=1 || !meta(s) {return nil}
			}
			start=stop
		}
		if start!=len(slots) {return nil}
	} else {
		for i:=range slots {
			if !meta(&slots[i]) {return nil}
		}
	}''')
b.write_text(s[:i]+q+s[j:])
