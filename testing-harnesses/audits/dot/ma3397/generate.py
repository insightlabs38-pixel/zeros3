from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func readBulkDescriptors(');j=s.index('// handleBulkFetch streams',i)
v=s[i:j]
p='\tvar recs []bulkRecord'
assert v.count(p)==1
v=v.replace(p,p+'''
    if ma3397BulkModes.Load()&1!=0{
        recs=make([]bulkRecord,0,min(int(br.left),(len(body)-bulkHeaderLen)/bulkDescLen))
    }''')
p='''	missing := make([]bulkRecord, 0)
	var total int64'''
assert v.count(p)==1
v=v.replace(p,'''    if ma3397BulkModes.Load()&2!=0{
        out:=make([]byte,bulkHeaderLen)
        var count int
        var total int64
        for _,rec:=range recs{
            if rec.dup{continue}
            if _,err:=srv.store.casStatOrVirtual(rec.sum);err!=nil{
                out=appendBulkDesc(out,rec.sum,rec.length)
                count++;total+=int64(rec.length)
            }
        }
        appendBulkHeader(out[:0],bulkKindMissing,count,total)
        w.Header().Set("Content-Type","application/octet-stream")
        w.Header().Set("Content-Length",strconv.Itoa(len(out)))
        w.WriteHeader(http.StatusOK)
        _,_=w.Write(out)
        return
    }
'''+p)
b.write_text(s[:i]+'var ma3397BulkModes atomic.Int32\n\n'+v+s[j:])
