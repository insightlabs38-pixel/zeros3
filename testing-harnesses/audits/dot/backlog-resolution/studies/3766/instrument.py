import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a='tbl := newDigestTable(mans.len())';assert s.count(a)==1
s=s.replace(a,'''hint3766 := mans.len()
	if reachMode3766.Load()!=0 && hint3766>=512 && hint3766<=reachBlock {hint3766=0}
	tbl := newDigestTable(hint3766)''',1)
a='''		analyzeBlock(ub, ue)
		mergeSteps(ue)''';assert s.count(a)==1
s=s.replace(a,''' 		analyzeBlock(ub, ue)
		if ub==0 && hint3766==0 && mans.len()>=512 {
			hint3766=chooseReachHint3766(mans.len(),verdicts)
			if tbl.len()!=0 {panic("test-only hint after merge")}
			*tbl=*newDigestTable(hint3766)
		}
		if ub==0 {reachChosen3766.Store(int64(hint3766))}
		mergeSteps(ue)''',1)
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
