from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:]);s=base.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a;s=s.replace(a,b,1)
replace('Commit VolumeCommitStats  `json:"stored"`\n}', 'Commit VolumeCommitStats  `json:"stored"`\n    Cut *CheckpointCutReceipt `json:"cut,omitempty"`\n}')
replace('func (s *Store) CheckpointSave(dir, tree string, expect uint64, like []string, partial, checksum bool) (res CheckpointResult, err error) {',Path('studies/5231/native.inc').read_text()+'\nfunc(s *Store) CheckpointSave(dir,tree string,expect uint64,like []string,partial,checksum bool)(CheckpointResult,error){return s.checkpointSaveIn(dir,tree,expect,like,partial,checksum,nil)}\nfunc (s *Store) checkpointSaveIn(dir, tree string, expect uint64, like []string, partial, checksum bool,cut *ckCut) (res CheckpointResult, err error) {')
a='host, err := ckHostFiles(dir)\n\tif err != nil {\n\t\treturn res, err\n\t}\n\tl, err := ckScan(host)';replace(a,a.replace('\n\tl, err :=', '\n    if cut!=nil{if err=cut.host(host);err!=nil{return res,err}}\n\tl, err :='))
replace('res.Stats = k.stats\n\tres.Root, err = t.Commit()\n\tres.Commit = t.LastCommit()','if cut!=nil{if err=cut.verify(t.Walk,func(p string)(io.ReaderAt,func()error,error){f,e:=t.OpenFile(p,os.O_RDONLY,0);if e!=nil{return nil,nil,e};return f,f.Close,nil});err!=nil{return res,err}}\nres.Stats = k.stats\n\tres.Root, err = t.Commit()\n\tres.Commit = t.LastCommit()\n    if err==nil&&cut!=nil{res.Cut=cut.bound(res.Root)}')
a='  status TREE                  formats, tensors, and what is missing';replace(a,'  save-cut DIR [TREE] -manifest FILE   local save with explicit producer version, complete parts and staged file hashes\n  verify-cut TREE -manifest FILE      local verify producer cut against pinned generation\n'+a)
a='func runCheckpoint(args []string) {';replace(a,a+'\n    if len(args)>0&&(args[0]=="save-cut"||args[0]=="verify-cut"){runCheckpointCut(args[1:],args[0]=="verify-cut");return}')
out.write_text(s)
