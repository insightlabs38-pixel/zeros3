import pathlib,sys
p=pathlib.Path('studies/3121/stock_oracle_test.go').read_text();p=p[p.index('type pqGeoDecl3121'):].replace('3121','Native')
# Explicit inspection must refuse a duplicate schema/rowgroup metadata list,
# not overwrite a prior declaration. Default generic parser behavior is untouched.
p=p.replace('r := repTCNewReader(f.Raw, f.lim.Thrift)','r := repTCNewReader(f.Raw, f.lim.Thrift)\n seenSchema,seenGroups:=false,false')
p=p.replace('case id == 2 && t == repTCList:\n\t\t\tet, n, e := r.ListHeader()','case id == 2 && t == repTCList:\n if seenSchema{return fmt.Errorf("duplicate geo schema")};seenSchema=true\n\t\t\tet, n, e := r.ListHeader()',1)
p=p.replace('case id == 4 && t == repTCList:\n\t\t\tet, n, e := r.ListHeader()','case id == 4 && t == repTCList:\n if seenGroups{return fmt.Errorf("duplicate geo rowgroups")};seenGroups=true\n\t\t\tet, n, e := r.ListHeader()',1)
assert 'seenSchema=true' in p and 'seenGroups=true' in p
s=pathlib.Path(sys.argv[1]).read_text();pathlib.Path(sys.argv[2]).write_text(s+'\n'+p+'\n'+pathlib.Path('studies/3124/public.go.txt').read_text()+'\n')
