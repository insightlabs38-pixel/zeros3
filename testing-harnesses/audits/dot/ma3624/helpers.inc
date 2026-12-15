func ma3624ProjectHistory(g *nsGen,payload []byte,bucket,key string,keep *int,cutoff *time.Time)([]historyPruneVersion,int,error){
	r:=nsReader{b:payload,strs:g.strs}
	n:=r.uv()
	if r.err!=nil || n==0 || n>uint64(len(payload)){return nil,0,errNSCorrupt}
	limit:=int(n)
	if keep!=nil{limit=max(0,limit-*keep)}
	var out []historyPruneVersion
	if cutoff==nil&&limit>0{out=make([]historyPruneVersion,0,limit)}
	var seq uint64
	unordered:=false
	for i:=range int(n){
		fl:=r.take(1)
		if r.err!=nil{return nil,0,r.err}
		flags:=fl[0]
		prior:=seq;seq+=r.uv();if seq<prior{unordered=true}
		var at time.Time
		if flags&nsFlagUTC!=0{
			sec,b:=binary.Varint(r.b)
			if b<1{return nil,0,errNSCorrupt}
			r.b=r.b[b:]
			at=time.Unix(sec,int64(r.uv())).UTC()
		}else if e:=at.UnmarshalBinary(r.lenBytes());e!=nil{return nil,0,e}
		selected:=i<limit&&(cutoff==nil||at.Before(*cutoff))
		var reason string
		if selected{reason=r.ref()}else{r.skipRef()}
		r.skipRef() // content type does not enter a prune receipt
		rawSum:=r.take(sha256.Size)
		size:=int64(r.uv())
		var name string
		if selected&&flags&nsFlagVersionID==0{
			var scratch [36]byte
			name=string(r.identityUUID(flags,scratch[:0]))
		}else{
			if flags&nsFlagUUID!=0{r.take(16)}else{r.lenBytes()}
			if flags&nsFlagETag!=0{r.take(16)}else{r.lenBytes()}
		}
		if flags&nsFlagVersionID!=0{
			if flags&nsFlagIDUUID!=0{
				u:=r.take(16)
				if selected&&r.err==nil{var scratch [36]byte;name=string(nsAppendUUID(scratch[:0],u))}
			}else{
				v:=r.lenBytes()
				if selected{name=string(v)}
			}
		}
		if r.err!=nil||size<0{return nil,0,errNSCorrupt}
		if selected{
			var sha [32]byte
			copy(sha[:],rawSum)
			out=append(out,historyPruneVersion{Bucket:bucket,Key:key,VersionID:name,Size:size,ArchivedAt:at.UTC(),Reason:reason,seq:seq,manSHA:sha})
		}
	}
	if len(r.b)!=0{return nil,0,errNSCorrupt}
	if unordered{return ma3624StockHistory(g,payload,bucket,key,keep,cutoff)}
	return out,int(n),nil
}
func ma3624StockHistory(g *nsGen,payload []byte,bucket,key string,keep *int,cutoff *time.Time)([]historyPruneVersion,int,error){
	rows,e:=g.decodeHistory(payload)
	if e!=nil{return nil,0,e}
	var out []historyPruneVersion
	vs:=selectPruneVersions(rows,keep,cutoff)
	if len(vs)>0{out=make([]historyPruneVersion,0,len(vs))}
	for _,v:=range vs{
		out=append(out,historyPruneVersion{Bucket:bucket,Key:key,VersionID:v.versionID,Size:v.size,ArchivedAt:v.archivedAt.UTC(),Reason:v.reason,seq:v.seq,manSHA:v.manifestSHA256})
	}
	return out,len(rows),nil
}
