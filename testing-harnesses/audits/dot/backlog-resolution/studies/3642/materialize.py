import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='4a44ef26925379e38b4b31c7e6674a826a3b31d2';out=s
old='''// Exact current repObject private wire accounting for a translation's
// stored-only ordered members and no indexes. Admission checks the complete
// record, not just the recipe's direct limit.''';new='''// Exact current repObject private wire accounting for a translation's
// stored-only ordered members and no indexes. Admission checks the complete
// logical record against existing production reader and descriptor budgets;
// the compiled root producer independently splits oversized physical records.''';assert out.count(old)==1;out=out.replace(old,new)
old='''	uv := func(n uint64) int { return (bits.Len64(n|1) + 6) / 7 }
	size := len(repMagic) + 2 + uv(uint64(i.Size)) + uv(uint64(len(members))) + uv(uint64(recipe)) + recipe + 1
	for _, m := range members {
		if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax {
			return repDirectMax + 1
		}
		size += 33 + uv(uint64(m.Size))
		if size > repDirectMax {
			return repDirectMax + 1
		}
	}
	return size''';new='''	uv := func(n uint64) int { return (bits.Len64(n|1) + 6) / 7 }
    lim:=repProdLimits.norm()
    capBytes:=int(min(lim.MaxRepBytes,repMaxDescSize))
    if len(members)>lim.MaxMembers{return capBytes+1}
	size := len(repMagic) + 2 + uv(uint64(i.Size)) + uv(uint64(len(members))) + uv(uint64(recipe)) + recipe + 1
	for _, m := range members {
		if m.Role != repStored || m.Size < 1 || m.Size > repDirectMax {
			return capBytes + 1
		}
		size += 33 + uv(uint64(m.Size))
		if size > capBytes {
			return capBytes + 1
		}
	}
	return size''';assert out.count(old)==1;out=out.replace(old,new)
old='''// Compact fallback is automatic only where the old recipe or expanded
// metadata failed, and the new representation fits the existing direct cap.''';new='''// Compact fallback is automatic only where the old recipe or expanded
// metadata failed. Its recipe still fits the existing direct cap, while
// a larger complete logical record uses the existing root descriptor.''';assert out.count(old)==1;out=out.replace(old,new)
old='''if len(wire) > repDirectMax || translateDirectRecordSize(i, members, len(wire)) > repDirectMax {''';new='''if len(wire) > repDirectMax || int64(translateDirectRecordSize(i, members, len(wire))) > min(repProdLimits.norm().MaxRepBytes,repMaxDescSize) {''';assert out.count(old)==1;out=out.replace(old,new)
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3642/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')))
