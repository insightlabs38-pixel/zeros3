from pathlib import Path
d=Path(__file__).parent
base=Path('/tmp/zs-base223/zeros3.go').read_text()
a=base.index('func (s *Store) ArrayImportDir(');b=base.index('// arrayShardCuts says',a)
old=base[a:b]
ref=Path('/tmp/zs-resume/studies/2198/regression_test.go').read_text()
ra=ref.index('func (s *Store) arrayImportStream2198(');rb=ref.index('func TestBacklogNativeArrayImportRetention2198',ra)
impl=ref[ra:rb].replace('arrayImportStream2198(', 'ArrayImportDir(')
# Preserve the proven per-file staging semantics; do not retain an unused
# arrayFiles overlay while direct operations are constructed.
impl=impl.replace('\t\tp := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}\n','').replace('\n\t\t\tp.files.rd = rd','').replace('p.res.Files','res.Files').replace('p.res.FileBytes','res.FileBytes').replace('p.res.StoredNew','res.StoredNew')
# Total only controls sink packing, not correctness. Reject arithmetic overflow.
impl=impl.replace('total += sizes[rel]','if sizes[rel]<0 || total>math.MaxInt64-sizes[rel]{return false,arrayErr("array import byte total overflow")};total += sizes[rel]')
(d/'modified.go').write_text(base[:a]+impl+base[b:])
(d/'stock_oracle_test.go').write_text('package main\nimport("context";"path";"strings")\n'+old.replace('ArrayImportDir(', 'stockArrayImport2218('))
test=ref[:ra]+ref[rb:]
test=test.replace('TestBacklogNativeArrayImportRetention2198','TestBacklogNativePerFileArrayImport2218').replace('s.ArrayImportDir(ctx, root+"/data", "", "")','s.stockArrayImport2218(ctx, root+"/data", "", "")').replace('s.arrayImportStream2198(ctx, root+"/data", "", "")','s.ArrayImportDir(ctx, root+"/data", "", "")')
# Oracle test retains original before/after performance panel, and distinct
# existing-tree/cancel path controls below. Fix imports after extraction.
for name in ['"encoding/hex"','"path"','"slices"','"strings"']:
 test=test.replace('\n\t'+name,'')
test += '''
func TestBacklogNativePerFileArrayImportExisting2218(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};ctx:=context.Background();s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 g,e:=s.ArrayImportDir(ctx,"/tmp/zs-resume/studies/2189/actual","","");must(e)
 n,e:=s.ArrayImportDir(ctx,"/tmp/zs-resume/studies/2196/data/weather-new",g.Tree,"other");must(e)
 if n.Generation!=g.Generation+1{t.Fatal("existing tree publication")}
 a,e:=s.ArrayCheck(g.Tree,g.Generation,"plain",true);must(e);if a.Damaged!=0||len(a.Arrays)!=1||a.Arrays[0].Digest!="cc5279d7102d74ed22a07918b0711a3e92fa13f93ac9ebcabeec5d3f2341e013"{t.Fatal("old root identity",a)}
 b,e:=s.ArrayCheck(g.Tree,n.Generation,"other",true);must(e);if b.Damaged!=0||len(b.Arrays)!=1||b.Arrays[0].Digest!="6297780dd3041822de3386e611740fe064a2d267ce55ec5519a74b7538077eb9"{t.Fatal("new subtree identity",b)}
 if _,e=s.ArrayImportDir(ctx,"/tmp/zs-resume/studies/2196/data/weather-new",g.Tree,"other");e==nil{t.Fatal("existing path must refuse")}
 canceled,cancel:=context.WithCancel(ctx);cancel();if _,e=s.ArrayImportDir(canceled,"/tmp/zs-resume/studies/2196/data/weather-new",g.Tree,"canceled");e==nil{t.Fatal("canceled import")}
 rd,e:=s.FileTreeOpenReader(g.Tree,0);must(e);if rd.root.Gen!=n.Generation{t.Fatal("failed/canceled generation advanced")};rd.Close()
 deep,e:=s.Verify(true);must(e);if !deep.OK(){t.Fatal(deep.Issues)}
}
'''
(d/'regression_test.go').write_text(test)
