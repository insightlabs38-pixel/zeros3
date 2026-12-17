from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
key='t.Setenv("TMPDIR",p)'
assert s.count(key)==1
s=s.replace(key,key+'''
	t.Setenv("GOTMPDIR",p)
	var fsStat syscall.Statfs_t
	actual:=t.TempDir()
	if e:=syscall.Statfs(actual,&fsStat);e!=nil||fsStat.Type!=0xEF53{
		t.Fatal("actual test store is not on the ext-family workspace",e,fsStat.Type)
	}
	t.Logf("MA4628 actual_store_filesystem_magic=%x",fsStat.Type)
''')
s=s.replace('"time"','"time"\n "syscall"').replace('TestMA4604Ext4BackupHoldout','TestMA4628Ext4BackupHoldout').replace('MA4604 stage=','MA4628 stage=').replace('MA4604 signed','MA4628 signed')
needle=' t.Logf("MA4628 signed_exact=%d",len(samples))'
assert s.count(needle)==1
s=s.replace(needle,'''    aBytes,aN:=ma4628UniqueBlocks(t,a)
    abBytes,abN:=ma4628UniqueBlocks(t,a,b)
    rBytes,rN:=ma4628UniqueBlocks(t,restored)
    t.Logf("MA4628 mount_file_blocks capture=%d capture_inodes=%d generations=%d generations_inodes=%d restored=%d restored_inodes=%d",aBytes,aN,abBytes,abN,rBytes,rN)
'''+needle)
s+='''
func ma4628UniqueBlocks(t *testing.T, roots ...string)(int64,int){
    t.Helper()
    type inodeKey struct{dev,ino uint64}
    seen:=map[inodeKey]bool{}
    var blocks int64
    for _,root:=range roots{
        if err:=filepath.WalkDir(root,func(p string,ent fs.DirEntry,e error) error {
            if e!=nil{return e}
            if !ent.Type().IsRegular(){return nil}
            info,e:=ent.Info();if e!=nil{return e}
            st,ok:=info.Sys().(*syscall.Stat_t)
            if !ok{return fmt.Errorf("no inode accounting for %s",ent.Name())}
            key:=inodeKey{uint64(st.Dev),uint64(st.Ino)}
            if !seen[key]{seen[key]=true;blocks+=st.Blocks*512}
            return nil
        });err!=nil{t.Fatal(err)}
    }
    return blocks,len(seen)
}
'''
b.write_text(s)
