#!/usr/bin/env python3
"""Actual offline Git bundle history and base-closure control, no remote."""
import subprocess, tempfile, pathlib, hashlib, json, os
R=pathlib.Path(__file__).resolve().parents[2]
source=pathlib.Path(os.environ['ZS_GO_ROOT'])/'src'
inv={x['name']:x for x in json.loads((R/'studies/5061/out/source.json').read_text())}
files=['cmd/compile/internal/ssa/opGen.go','cmd/compile/internal/ssa/rewrite386.go','cmd/compile/internal/ssa/_gen/simdAMD64ops.go','cmd/cgo/gcc.go']
v=[]
for name in files:
 b=(source/name).read_bytes(); e=inv[name]; assert len(b)==e['bytes'] and hashlib.sha256(b).hexdigest()==e['sha256'];v.append(b)
env=os.environ.copy();env.update(GIT_AUTHOR_NAME='Fixture',GIT_AUTHOR_EMAIL='fixture@example.invalid',GIT_COMMITTER_NAME='Fixture',GIT_COMMITTER_EMAIL='fixture@example.invalid',GIT_AUTHOR_DATE='2026-12-31T00:00:00+00:00',GIT_COMMITTER_DATE='2026-12-31T00:00:00+00:00',GIT_CONFIG_NOSYSTEM='1',GIT_CONFIG_GLOBAL='/dev/null')
def run(w,*args,ok=True):
 p=subprocess.run(['git','-C',str(w),*args],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE);assert (p.returncode==0)==ok,(args,p.stdout,p.stderr);return p.stdout.decode(errors='replace').strip()
with tempfile.TemporaryDirectory(prefix='zs-bundle5103-') as name:
 w=pathlib.Path(name);src=w/'native';dst=w/'receiver';empty=w/'empty';src.mkdir();dst.mkdir();empty.mkdir()
 for p in (src,dst,empty):run(p,'init','-q','-b','main')
 def commit(msg):run(src,'add','-A');run(src,'commit','-q','-m',msg);return run(src,'rev-parse','HEAD')
 (src/'code.go').write_bytes(v[0]);(src/'secondary.go').write_bytes(v[1]);base=commit('base');run(src,'tag','base',base)
 (src/'code.go').write_bytes(v[2]);mid=commit('transient');midblob=run(src,'rev-parse',f'{mid}:code.go')
 (src/'third.go').write_bytes(v[3]);mid2=commit('new-file')
 (src/'code.go').write_bytes(v[0]);tip=commit('revert transient')
 full=w/'base.bundle';inc=w/'incremental.bundle';run(src,'bundle','create',str(full),'base');run(src,'bundle','create',str(inc),'base..main')
 run(empty,'bundle','verify',str(inc),ok=False);run(dst,'fetch','-q',str(full),'refs/tags/base:refs/tags/base');run(dst,'fsck','--full');run(dst,'bundle','verify',str(inc))
 run(dst,'cat-file','-e',midblob,ok=False);run(dst,'fetch','-q',str(inc),'refs/heads/main:refs/heads/imported');run(dst,'fsck','--full')
 for commit_id in (base,mid,mid2,tip):assert run(dst,'rev-parse',commit_id)==commit_id
 assert run(dst,'rev-parse',f'{tip}:code.go')==run(dst,'rev-parse',f'{base}:code.go')
 assert subprocess.check_output(['git','-C',str(dst),'cat-file','blob',midblob],env=env)==v[2]
 print(json.dumps(dict(git=subprocess.check_output(['git','--version'],text=True).strip(),base=base,intermediate=mid,intermediate2=mid2,tip=tip,transient_blob=midblob,transient_bytes=len(v[2]),base_bundle=full.stat().st_size,incremental_bundle=inc.stat().st_size,incremental_sha256=hashlib.sha256(inc.read_bytes()).hexdigest(),base_absent_refused=True,exact_history=True,independent_fsck=True)))
