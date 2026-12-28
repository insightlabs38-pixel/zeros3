from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); c=Path(__file__).with_name('candidate.txt').read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a))
 s=s.replace(a,b)
replace('type RemoteBackupVerifyReport struct {','type RemoteBackupVerifyReport struct {\n Detached bool `json:"detached,omitempty"`')
replace('func RemoteBackupVerify(artifact string, remote bool) (RemoteBackupVerifyReport, error) {','''func RemoteBackupVerify(artifact string, remote bool) (RemoteBackupVerifyReport, error) {
 if _,err:=os.Lstat(filepath.Join(artifact,detachedBackupName));!os.IsNotExist(err){
  r,err:=detachedBackupRecordAt(artifact);if err!=nil{return RemoteBackupVerifyReport{},err}
  rep:=RemoteBackupVerifyReport{Backup:r.Backup,Detached:true,Files:r.Files,Bytes:r.Bytes}
  return rep,detachedBackupCheck(artifact,r)
 }''')
replace('func RemoteBackupRestore(opt RemoteRestoreOptions) (RemoteRestoreReport, error) {','''func RemoteBackupRestore(opt RemoteRestoreOptions) (RemoteRestoreReport, error) {
 if _,err:=os.Lstat(filepath.Join(opt.Artifact,detachedBackupName));!os.IsNotExist(err){
  r,err:=detachedBackupRecordAt(opt.Artifact);if err!=nil{return RemoteRestoreReport{},err}
  return restoreDetachedBackup(opt,r)
 }''')
replace('// restoreProgressName is the copy checkpoint inside a restore\'s staging',c+'// restoreProgressName is the copy checkpoint inside a restore\'s staging')
replace('[]string{"create", "list", "verify", "release", "restore"}','[]string{"create", "list", "verify", "release", "restore", "detach"}')
replace('usage: zeros3 remote backup create|list|verify|release|restore ...','usage: zeros3 remote backup create|list|verify|release|restore|detach ...')
replace('case "restore":\n\t\temit(RemoteBackupRestore','case "detach":\n emit(RemoteBackupDetach(*artifact,*dest))\n case "restore":\n\t\temit(RemoteBackupRestore')
p.write_text(s)
