package main

import (
    "bytes"
    "os"
    "path/filepath"
    "testing"
)
func TestMA3070IteratorReset(t *testing.T) {
    srv,keys:=df68Store(t,1200,3070)
    s:=srv.store
    if err:=s.nsConsolidate(true);err!=nil {t.Fatal(err)}
    table:=s.ns.obj
    if table.pages()<2 {t.Fatalf("insufficient real pages: %d",table.pages())}
    scratch:=table.iter(nsKey("bkt",""))
    for _,from:=range append([]string{"","a","a/","\xff\xff","日本/","nonmatching"},keys...) {
        from=nsKey("bkt",from)
        scratch.resetFrom(from)
        fresh:=table.iter(from)
        for range 5 {
            if scratch.err!=nil || fresh.err!=nil || scratch.ok!=fresh.ok {
                t.Fatalf("seek %q state differs: %v %v",from,scratch.err,fresh.err)
            }
            if !fresh.ok {break}
            if !bytes.Equal(scratch.key,fresh.key)||!bytes.Equal(scratch.payload,fresh.payload){
                t.Fatalf("seek %q bytes differ",from)
            }
            scratch.next();fresh.next()
        }
    }
    freshFile,err:=os.Open(filepath.Join(s.root,"journal",nsGenName))
    if err!=nil { t.Fatal(err) }
    defer freshFile.Close()
    independentTable:=*table
    independentTable.g=&nsGen{f:freshFile,id:table.g.id,cache:&nsPageCache{}}
    from:=nsKey("bkt",keys[0])
    scratch=independentTable.iter(from)
    if !scratch.ok||scratch.err!=nil {t.Fatalf("expected healthy seek: %v",scratch.err)}
    if err:=freshFile.Close();err!=nil {t.Fatal(err)}
    scratch.resetFrom(from)
    if scratch.ok||scratch.err==nil||scratch.payload!=nil {t.Fatalf("seek masked read fault: %v",scratch.err)}
    independentTable.g=table.g
    scratch.resetFrom(from)
    if !scratch.ok||scratch.err!=nil{t.Fatalf("reset retained old fault: %v",scratch.err)}
    t.Logf("MA3070 exact iterator seeks=%d plus real read-fault reset; pages=%d",len(keys)+6,table.pages())
}
