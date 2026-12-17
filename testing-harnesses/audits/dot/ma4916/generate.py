from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()+"""

// MA4916 is an exploratory function called only by its benchmark.
// Keep directory enumeration and every classification callback serial.
func walkFileBytesMA4916(root string, isUnreachable func(string)bool,workers int)(fileScanTotals,error){
    var t fileScanTotals
    var names [128]fs.DirEntry
    var sizes [128]int64
    var failures [128]error
    n:=0
    flush:=func()error{
        if n>=32{
            parallelFor(n,workers,8,func(i int){
                info,err:=names[i].Info()
                failures[i]=err
                if err==nil{sizes[i]=info.Size()}
            })
        }
        for i:=0;i<n;i++{
            if n<32{
                info,err:=names[i].Info()
                failures[i]=err
                if err==nil{sizes[i]=info.Size()}
            }
            if failures[i]!=nil{return failures[i]}
            size:=sizes[i]
            t.totalBytes+=size
            t.totalCount++
            if isUnreachable(names[i].Name()){
                t.unreachableBytes+=size
                t.unreachableCount++
            }
        }
        clear(names[:n]);n=0
        return nil
    }
    err:=filepath.WalkDir(root,func(path string,d fs.DirEntry,err error)error{
        if err!=nil||d.IsDir(){ // the first branch permits a nil root entry
            if e:=flush();e!=nil{return e}
            if os.IsNotExist(err){return nil}
            return err
        }
        names[n]=d;n++
        if n==len(names){return flush()}
        return nil
    })
    if err==nil{err=flush()}
    if err!=nil&&!os.IsNotExist(err){return fileScanTotals{},err}
    return t,nil
}
"""
q.write_text(s)
