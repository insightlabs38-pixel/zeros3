from pathlib import Path
import hashlib,subprocess,re,json
p=Path('/tmp/zs-base215/zeros3.go');raw=p.read_bytes();s=raw.decode()
assert subprocess.check_output(['git','hash-object',str(p)]).decode().strip()=='57fb5ab3bb14a7bbd6c84ac480afda30296e8156'
def portion(a,b):
 i=s.index(a);j=s.index(b,i);return s[i:j]
freeze=portion('func (s *Store) nsFreeze(', '// nsConsolidate folds')
write=portion('func (s *Store) nsWriteGeneration(', 'meta.Buckets, meta.Uploads = snap.buckets')
assert 'SortFunc' not in freeze and 'SortFunc(snap.buckets' in write and 'SortFunc(snap.uploads' in write and 'SortFunc(snap.uploads[i].Parts' in write
worker=portion('func (s *Store) nsConsolidateAt(', '// nsNotePublished')
assert 'next <= covered' in worker and '!s.nsDebtDue()' in worker and 'ns.closing' in worker and 'max(nsDebtFloor, ns.pubBytes)' in worker and 'nsDebtFloor int64 = 16 << 20' in worker
callers=[];fn=''
for i,line in enumerate(s.splitlines(),1):
 if line.startswith('func '):fn=line
 if 's.nsMetadataDebtApplied()' in line:callers.append(dict(line=i,function=fn))
assert all(any(x in y['function'] for y in callers)for x in ['createMultipartUpload','commitPartRecord','abortMultipartUpload'])
off=portion('func (s *Store) offloadCandidates(', '// remoteCollectDue')
assert 's.offloadKeptEpoch == s.offloadRootsEpoch.Load()' in off and '(keptCurrent && s.offloadKept[p.id])' in off
scan=portion('func (s *Store) remoteOffload(', 'var cands []offloadMember')
assert 'reachabilityScan' in scan and 's.offloadKeptEpoch = keptEpoch' in scan
calls=[];fn=''
for i,line in enumerate(s.splitlines(),1):
 if line.startswith('func '):fn=line
 if 's.offloadRootsEpoch.Add(1)'in line:calls.append(dict(line=i,function=fn))
assert len(calls)>=5
out=dict(engine_sha256=hashlib.sha256(raw).hexdigest(),engine_blob='57fb5ab3bb14a7bbd6c84ac480afda30296e8156',freeze_sort_outside=True,byte_floor=16<<20,multipart_metadata_debt_callers=callers,post_build_debt_recheck=True,offload_epoch_root_removals=calls,offload_fresh_authoritative_scan=True,ext4_mount=subprocess.check_output(['findmnt','-no','FSTYPE,OPTIONS','-T','.']).decode().strip())
Path('/tmp/zs-resume/studies/2052/results.json').write_text(json.dumps(out,indent=2));print(json.dumps(out,indent=2))
