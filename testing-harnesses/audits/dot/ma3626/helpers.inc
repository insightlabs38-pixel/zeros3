// ma3626ReusePruneFrames borrows mode-owned scratch. The callback
// may read a payload synchronously; it must copy it to retain it.
func ma3626ReusePruneFrames(vs []historyPruneVersion,target int,reuseRows bool,emit func([]byte)error)error{
	var cur journalPruneHistoryPayload
	var b bytes.Buffer
	enc:=json.NewEncoder(&b)
	size:=0
	flush:=func()error{
		if len(cur.Entries)==0{return nil}
		b.Reset()
		if err:=enc.Encode(cur);err!=nil{return err}
		data:=bytes.TrimSuffix(b.Bytes(),[]byte{10})
		if err:=emit(data);err!=nil{return err}
		if b.Cap()>1<<20{b=bytes.Buffer{}}
		if reuseRows&&cap(cur.Entries)<=1<<14{
			for i:=range cur.Entries{
				e:=&cur.Entries[i]
				if cap(e.VersionIDs)>1<<15{e.VersionIDs=nil}else{clear(e.VersionIDs);e.VersionIDs=e.VersionIDs[:0]}
				e.Bucket,e.Key="",""
			}
			cur.Entries=cur.Entries[:0]
		}else{cur=journalPruneHistoryPayload{}}
		size=0
		return nil
	}
	for _,v:=range vs{
		n:=len(cur.Entries)
		if n==0||cur.Entries[n-1].Bucket!=v.Bucket||cur.Entries[n-1].Key!=v.Key{
			if reuseRows&&n<cap(cur.Entries){cur.Entries=cur.Entries[:n+1];cur.Entries[n].Bucket=v.Bucket;cur.Entries[n].Key=v.Key}else{
				cur.Entries=append(cur.Entries,journalPruneHistoryEntry{Bucket:v.Bucket,Key:v.Key})
			}
			size+=len(v.Bucket)+len(v.Key)+64
			n++
		}
		cur.Entries[n-1].VersionIDs=append(cur.Entries[n-1].VersionIDs,v.VersionID)
		size+=len(v.VersionID)+4
		if size>=target {if err:=flush();err!=nil{return err}}
	}
	return flush()
}
