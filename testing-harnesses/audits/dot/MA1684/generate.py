from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1683/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (store *Store) gcOffline(');b=s.index('\nfunc ',a+1)
q=s[a:b]
q=q.replace('var unreachableChunkPaths, unreachableManifestPaths []string','''var unreachableChunkPaths, unreachableManifestPaths []string
	walk:=filepath.WalkDir
	if !apply && ma1684NoLeafPath {walk=walkGCDryEntries}''')
q=q.replace('scanErr := filepath.WalkDir(', 'scanErr := walk(').replace('scanErr = filepath.WalkDir(', 'scanErr = walk(')
assert q.count('walk(')==2
helper='''var ma1684NoLeafPath bool

// Only the two dry-run callbacks (which do not use file paths or skip
// sentinels) may call this. Match the incumbent sorted physical walk
// and never follow a symlink. Keep the normal root/error edge behavior.
func walkGCDryEntries(root string,visit fs.WalkDirFunc)error{
	info,err:=os.Lstat(root)
	if err!=nil{return visit(root,nil,err)}
	if !info.IsDir(){return visit(root,fs.FileInfoToDirEntry(info),nil)}
	return walkGCDryDir(root,fs.FileInfoToDirEntry(info),visit)
}

func walkGCDryDir(dir string,entry fs.DirEntry,visit fs.WalkDirFunc)error{
	if err:=visit(dir,entry,nil);err!=nil{return err}
	entries,err:=os.ReadDir(dir)
	if err!=nil{if e:=visit(dir,entry,err);e!=nil{return e}}
	for _,e:=range entries{
		if e.IsDir(){
			if err:=walkGCDryDir(filepath.Join(dir,e.Name()),e,visit);err!=nil{return err}
		}else if err:=visit("",e,nil);err!=nil{return err}
	}
	return nil
}

'''
p.write_text(s[:a]+helper+q+s[b:])
