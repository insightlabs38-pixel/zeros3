func ma3640DirectVersionJSON(out io.Writer,entries []*historyVersionEntry,cur *objectEntry)error{
	w:=bufio.NewWriterSize(out,64<<10)
	n:=len(entries)
	if cur!=nil{n++}
	if n==0{
		if _,err:=io.WriteString(w,"null\n");err!=nil{return err}
		return w.Flush()
	}
	if _,err:=io.WriteString(w,"[\n");err!=nil{return err}
	var row []byte
	for i:=0;i<n;i++{
		var id,tag,ctype string
		var size int64
		var archived time.Time
		old:=cur==nil||i>0
		deleted:=false
		if old {
			j:=i
			if cur!=nil{j--}
			v:=entries[len(entries)-1-j]
			id,tag,ctype,size,archived,deleted=v.versionID,v.etag,v.contentType,v.size,v.archivedAt.UTC(),v.reason==historyReasonDeleted
		}else{id,tag,ctype,size=cur.manifestUUID,cur.etag,cur.contentType,cur.size}
		row=append(row[:0],"  {\n    \"version_id\": "...)
		row=appendSnapJSONString(row,id)
		row=append(row,",\n    \"size\": "...)
		row=strconv.AppendInt(row,size,10)
		row=append(row,",\n    \"etag\": "...)
		row=appendSnapJSONString(row,tag)
		row=append(row,",\n    \"content_type\": "...)
		row=appendSnapJSONString(row,ctype)
		row=append(row,",\n    \"timestamp\": \""...)
		if old{row=archived.AppendFormat(row,time.RFC3339Nano)}
		row=append(row,"\",\n    \"status\": "...)
		if old{row=append(row,"\"historical\""...)}else{row=append(row,"\"current\""...)}
		if deleted{row=append(row,",\n    \"deleted\": true"...)}
		row=append(row,"\n  }"...)
		if i+1<n{row=append(row,',')}
		row=append(row,'\n')
		if _,err:=w.Write(row);err!=nil{return err}
	}
	if _,err:=io.WriteString(w,"]\n");err!=nil{return err}
	return w.Flush()
}
