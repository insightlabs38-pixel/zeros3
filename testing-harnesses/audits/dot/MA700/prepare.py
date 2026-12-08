from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (s *Store) keepBallast()')
b=s.index('// relieveSpace',a)
q=s[a:b]
def mod(a,b):
 global q
 assert q.count(a)==1
 q=q.replace(a,b)
mod('f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)','f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)')
mod('''\t\tzero := make([]byte, 64<<10)''','''        // The descriptor itself serializes use/removal of this staging
        // inode across owners. Recheck both names after acquisition.
        defer f.Close()
        if err = syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
            return err
        }
        if !spaceBallastRegularAt(f,tmp) { return fmt.Errorf("ballast staging inode changed") }
        if _, err:=os.Lstat(p); err==nil {return nil}
        if avail,_,err:=s.space.stat(s.root);err!=nil||avail<4*spaceBallastBytes {return nil}
        if err:=f.Truncate(0);err!=nil{return err}
        // Keep the descriptor's lock through rename and root directory sync.
        zero := make([]byte, 64<<10)''')
mod('''\t\tif cerr := f.Close(); err == nil {
\t\t\terr = cerr
\t\t}
''','') # defer releases only after namespace outcome.
mod('''\t\treturn err
\t}()
\tif err != nil {
\t\tos.Remove(tmp)
\t\tlog.Printf("zeros3: space ballast not kept: %v", err)
\t}
}''','''        if err != nil && spaceBallastRegularAt(f,tmp) { _=os.Remove(tmp) }
        return err
    }()
    if err != nil {
        log.Printf("zeros3: space ballast not kept: %v", err)
    }
}

// spaceBallastRegularAt confirms that the owned staging inode still
// occupies its reserved filename, not a replacement or a special file.
func spaceBallastRegularAt(f *os.File,p string) bool {
    opened,err:=f.Stat()
    if err!=nil || !opened.Mode().IsRegular(){return false}
    named,err:=os.Lstat(p)
    return err==nil && named.Mode().IsRegular() && os.SameFile(opened,named)
}

func releaseStagedBallast(path string) bool {
    f,err:=os.OpenFile(path,os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0)
    if err!=nil {return false}
    defer f.Close()
    if syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB)!=nil || !spaceBallastRegularAt(f,path) {
        return false
    }
    return os.Remove(path)==nil
}''')
mod('''// releaseBallast removes the ballast and reports whether there was one.
func (s *Store) releaseBallast(why string) bool {
\tp := filepath.Join(s.root, spaceBallastName)
\tif os.Remove(p) != nil {
\t\treturn false
\t}
\tsyncDir(s.root)
\tlog.Printf("zeros3: released the %d-byte space ballast: %s", spaceBallastBytes, why)
\treturn true
}''','''// releaseBallast removes the complete reserve and any abandoned staging
// inode. A live staging writer retains its lock; never unlink it solely in
// response to low space, because its descriptor would still pin the blocks.
func (s *Store) releaseBallast(why string) bool {
    p:=filepath.Join(s.root,spaceBallastName)
    staged:=releaseStagedBallast(p+".tmp")
    complete:=os.Remove(p)==nil
    if !staged && !complete {return false}
    syncDir(s.root)
    log.Printf("zeros3: released space ballast storage: %s",why)
    return true
}''')
Path(argv[2]).write_text(s[:a]+q+s[b:])
