# DF38 C12 mutant runner (usage: python3 -I mutants.py REPO OUTDIR [mutant ...]): copies the package,
# applies one mutation to zeros3.go and runs the DF38 tests; a mutant is killed when a test fails.
import os, re, shutil, subprocess, sys
SRC=sys.argv[1]; OUT=sys.argv[2]
src=open(SRC+'/zeros3.go').read()
def sub_once(s, a, b):
    assert s.count(a)==1, a[:60]; return s.replace(a,b)
def m_protected(s): return sub_once(s, "\t\tif prot.has(o.Key) {\n\t\t\trep.KeptProtected++", "\t\tif false && prot.has(o.Key) {\n\t\t\trep.KeptProtected++")
def m_validate(s): return sub_once(s, "\t\treturn nil, fmt.Errorf(\"remote registry is damaged: %w\", err)\n\t}\n\tif err := g.validate(); err != nil {", "\t\treturn nil, fmt.Errorf(\"remote registry is damaged: %w\", err)\n\t}\n\tif err := g.validate(); false && err != nil {")
def m_fence(s):
    i=s.index('func ownerRegistry('); j=s.index('\tswitch {\n\tcase g.OwnerEpoch != m.OwnerEpoch', i); k=s.index('\treturn g, etag, nil\n', j)
    return s[:j]+s[k:]
def m_role(s): return sub_once(s, "\tif m.Role != remoteRoleOwner {\n\t\treturn nil, fmt.Errorf(\"remote %s refused: this store is a protected", "\tif false && m.Role != remoteRoleOwner {\n\t\treturn nil, fmt.Errorf(\"remote %s refused: this store is a protected")
def m_f14(s): return sub_once(s, "\t} else if !rr.OK() {\n\t\treturn rep, fmt.Errorf(\"remote collect: live data is missing", "\t} else if false && !rr.OK() {\n\t\treturn rep, fmt.Errorf(\"remote collect: live data is missing")
muts=[('protected-set',m_protected),('registry-validation',m_validate),('owner-fence',m_fence),('artifact-role',m_role),('f14-reachability',m_f14)]
only=sys.argv[3:]
for name,fn in muts:
    if only and name not in only: continue
    d=f'{OUT}/{name}'; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    for f in os.listdir(SRC):
        if f.endswith('.go') or f=='go.mod': shutil.copy(f'{SRC}/{f}', d)
    open(f'{d}/zeros3.go','w').write(fn(src))
    env=dict(os.environ); env.pop('AWS_ACCESS_KEY_ID',None); env.pop('AWS_SECRET_ACCESS_KEY',None)
    p=subprocess.run(['go','test','-run','^TestDF38','-count=1','.'],cwd=d,env=env,capture_output=True,text=True,timeout=1800)
    fails=sorted(set(re.findall(r'^--- FAIL: (TestDF38\w+)', p.stdout, re.M)))
    sub=sorted(set(re.findall(r'^    --- FAIL: (TestDF38\S+)', p.stdout, re.M)))
    print(f"{name}: {'KILLED' if p.returncode else 'SURVIVED'} by {len(fails)} tests: {' '.join(fails)}" + (f" (subtests: {' '.join(sub[:6])})" if sub else ''), flush=True)
    shutil.rmtree(d)
