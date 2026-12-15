from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func negotiateBulkMissing(')
j=s.index('// fetchBulkChunks',i)
orig=s[i:j]
copy=orig.replace('func negotiateBulkMissing(','func ma3379Negotiate(')
k=copy.index('\t\t\twant := make(map[string]int64')
z=copy.index('\n\t\t}()',k)
copy=copy[:k]+'''            return ma3379MissingResponse(resp.Body,batch,req,missing,ma3379Mode.Load())'''+copy[z:]
orig=orig.replace('func negotiateBulkMissing(', 'func ma3379StockNegotiation(')
# Extract the exact response loop as a second independent oracle for CPU/alloc pricing.
k=orig.index('\t\t\twant := make(map[string]int64')
z=orig.index('\n\t\t}()',k)
baseline=orig[k:z].replace('resp.Body','body')
tail='''
var ma3379Mode atomic.Int32
func ma3379PureStock(body io.Reader,batch []syncChunkDescriptor,missing map[string]bool) error {
'''+baseline+'''
}
func ma3379MissingResponse(body io.Reader,batch []syncChunkDescriptor,req []byte,missing map[string]bool,mode int32) error {
    if mode==0{return ma3379PureStock(body,batch,missing)}
    br,err:=newBulkReader(io.LimitReader(body,bulkFrameSize(bulkKindMissing,batch)+1),bulkKindMissing,bulkLimits{maxRecords:len(batch),allowEmpty:true})
    if err!=nil{return fmt.Errorf("bulk negotiate response: %w",err)}
    if br.left==0 {
        if err:=br.finish();err!=nil{return fmt.Errorf("bulk negotiate response: %w",err)}
        return nil
    }
    var lookup map[[32]byte]int
    var stock map[string]int64
    switch {
    case mode==1:
        stock=make(map[string]int64,len(batch))
        for _,d:=range batch{stock[strings.ToLower(d.SHA256)]=d.Length}
    case mode!=3 || br.left!=1:
        lookup=make(map[[32]byte]int,len(batch))
        for j,p:=0,bulkHeaderLen;j<len(batch);j,p=j+1,p+bulkDescLen {
            lookup[[32]byte(req[p:p+32])]=j
        }
    }
    for {
        rec,err:=br.next(nil)
        if err==io.EOF{break}
        if err!=nil{return fmt.Errorf("bulk negotiate response: %w",err)}
        if mode==1 {
            sha:=hex.EncodeToString(rec.sum[:])
            if l,ok:=stock[sha];!ok||l!=int64(rec.length){return fmt.Errorf("bulk negotiate response names unrequested chunk %s",sha)}
            missing[sha]=true
            continue
        }
        idx,found:=lookup[rec.sum]
        if lookup==nil {
            // The incumbent has last-wins matching for duplicate request
            // IDs even when case differs. Search in that same order.
            for j:=len(batch)-1;j>=0;j-- {
                p:=bulkHeaderLen+j*bulkDescLen
                if [32]byte(req[p:p+32])==rec.sum{idx,found=j,true;break}
            }
        }
        if !found||batch[idx].Length!=int64(rec.length){return fmt.Errorf("bulk negotiate response names unrequested chunk %x",rec.sum[:])}
        missing[strings.ToLower(batch[idx].SHA256)]=true
    }
    if err:=br.finish();err!=nil{return fmt.Errorf("bulk negotiate response: %w",err)}
    return nil
}
'''
s=s[:j]+orig+copy+tail+s[j:]
b.write_text(s)
