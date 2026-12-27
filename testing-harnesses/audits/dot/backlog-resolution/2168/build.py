from pathlib import Path
import re,difflib
base=Path('/tmp/zs-base219/zeros3.go').read_text()
r=Path('/tmp/zs-resume/studies/2165/regression_test.go').read_text()
helper=r[r.index('type capNode2165'):r.index('func TestBacklogActualExperimentPoolClosurePlan2165')]
for a,b in [('experimentClosure2165','poolExperimentParts'),('orderedParts2165','poolOrderedExperimentParts'),('capNode2165','poolExperimentNode'),('partKey2165','poolExperimentPartKey'),('ready2165','poolExperimentReady')]:
 helper=helper.replace(a,b)
helper=helper.replace('(PoolRoot, error)', '(string, []PoolPart, error)').replace('return PoolRoot{},', 'return "", nil,')
helper=helper.replace('if len(x.Capture.Missing) != 0 {','if x.Series != series || gen != 0 && x.Generation != gen {\n return "", nil, poolErr("experiment returned a different generation")\n }\n if len(x.Capture.Missing) != 0 {')
helper=helper[:helper.index('\tabout, e := poolAsk')]+'\treturn fmt.Sprintf("experiment:%s@%d", target.ID, target.Generation), parts, nil\n}\n\n'
helper=helper.replace('fmt.Errorf("invalid part")','poolErr("invalid experiment part")').replace('fmt.Errorf("conflicting commitment for %s", p.String())','poolErr("conflicting experiment commitment for %s", p.String())').replace('fmt.Errorf("cycle or incompatible typed generation order")','poolErr("experiment cycle or incompatible typed generation order")').replace('fmt.Errorf("incomplete capture member")','poolErr("incomplete capture member")').replace('fmt.Errorf("parent cycle")','poolErr("experiment parent cycle")')
helper+='''// poolCheckExperimentParts re-derives the semantic closure of a verified experiment root.
func poolCheckExperimentParts(cfg syncClientConfig, r *PoolRoot) error {
 name, experiment := strings.CutPrefix(r.Name, "experiment:")
 if !experiment { return nil }
 series, gen, err := captureArg(name)
 if err != nil { return err }
 actual, parts, err := poolExperimentParts(cfg,series,gen)
 if err != nil { return err }
 if actual != r.Name || !slices.Equal(parts,r.Parts) { return poolErr("experiment closure differs for %s",r.Name) }
 return nil
}
'''
s=base.replace('// poolRootAt finds out',helper+'\n// poolRootAt finds out',1)
s=s.replace('and capture:ID[@N]", name)', 'capture:ID[@N] and experiment:ID[@N]", name)',1)
a='\tcase "capture":\n\t\tc, err := captureGet(cfg, id, gen, true)'
b='\tcase "experiment":\n\t\tr.Name,r.Parts,err = poolExperimentParts(cfg,id,gen)\n\t\tif err != nil { return r,"",nil,err }; lineage="experiment:"+id\n'+a
assert s.count(a)==1;s=s.replace(a,b)
a='m.Verified, err = poolVerifyAt(to, r.Parts, bases)\n\tif err != nil {'
b='m.Verified, err = poolVerifyAt(to, r.Parts, bases)\n\tif err == nil {err=poolCheckExperimentParts(to,r)}\n\tif err != nil {'
assert s.count(a)==1;s=s.replace(a,b)
a='x.Verified, err = poolVerifyAt(p.cfg(m), r.Parts, bases)\n\t\treturn x, err'
b='x.Verified, err = poolVerifyAt(p.cfg(m), r.Parts, bases)\n\t\tif err == nil {err=poolCheckExperimentParts(p.cfg(m),r)}\n\t\treturn x, err'
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('ROOT: snapshot:ID, volume:ID[@N], tree:ID[@N] or capture:ID[@N]','ROOT: snapshot:ID, volume:ID[@N], tree:ID[@N], capture:ID[@N] or experiment:ID[@N]')
s=s.replace('A capture\'s parts are its members and then its record.','A capture\'s parts are its members then its record; an experiment additionally includes its ancestor closure.')
s=s.replace('snapshot:ID, volume:ID@N, tree:ID@N or capture:ID@N','snapshot:ID, volume:ID@N, tree:ID@N, capture:ID@N or experiment:ID@N')
s=s.replace('snapshot:BUCKET/PREFIX, volume:ID, tree:ID or capture:ID','snapshot:BUCKET/PREFIX, volume:ID, tree:ID, capture:ID or experiment:ID')
p=Path('/tmp/zs-resume/studies/2168')
(p/'modified.go.txt').write_text(s)
(p/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
