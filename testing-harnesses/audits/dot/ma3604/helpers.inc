func ma3604WriteVersions(out io.Writer,entries []*historyVersionEntry,cur *objectEntry,asJSON,bounded bool)error{
	n:=len(entries)
	if cur!=nil{n++}
	rowAt:=func(i int)versionRow{
		if cur!=nil {
			if i==0{return versionRow{VersionID:cur.manifestUUID,Size:cur.size,ETag:cur.etag,ContentType:cur.contentType,Status:"current"}}
			i--
		}
		e:=entries[len(entries)-1-i]
		return versionRow{VersionID:e.versionID,Size:e.size,ETag:e.etag,ContentType:e.contentType,Timestamp:e.archivedAt.UTC().Format(time.RFC3339Nano),Status:"historical",Deleted:e.reason==historyReasonDeleted}
	}
	var rows []versionRow
	if !bounded {
		for i:=0;i<n;i++{rows=append(rows,rowAt(i))}
		if asJSON {
			enc:=json.NewEncoder(out)
			enc.SetIndent("","  ")
			return enc.Encode(rows)
		}
	}
	get:=rowAt
	dst:=out
	var bw *bufio.Writer
	if bounded {
		bw=bufio.NewWriterSize(dst,64<<10)
		dst=bw
	} else {
		get=func(i int)versionRow{return rows[i]}
	}
	flush:=func()error{if bw==nil{return nil};return bw.Flush()}
	write:=func(s string)error{_,e:=io.WriteString(dst,s);return e}
	if asJSON {
		if n==0 {
			if e:=write("null\n");e!=nil{return e}
			return flush()
		}
		if e:=write("[\n");e!=nil{return e}
		var buf bytes.Buffer
		enc:=json.NewEncoder(&buf)
		enc.SetIndent("  ","  ")
		for i:=0;i<n;i++{
			buf.Reset()
			if e:=enc.Encode(get(i));e!=nil{return e}
			if e:=write("  ");e!=nil{return e}
			p:=bytes.TrimSuffix(buf.Bytes(),[]byte{10})
			if _,e:=dst.Write(p);e!=nil{return e}
			if i+1<n{if e:=write(",");e!=nil{return e}}
			if e:=write("\n");e!=nil{return e}
		}
		if e:=write("]\n");e!=nil{return e}
		return flush()
	}
	if n==0 {
		if e:=write("zeros3: no current or historical versions for this key\n");e!=nil{return e}
		return flush()
	}
	if _,e:=fmt.Fprintf(dst,"%-38s %-12s %10s %-30s %s\n","VERSION-ID","STATUS","SIZE","TIMESTAMP","ETAG");e!=nil{return e}
	for i:=0;i<n;i++{
		r:=get(i)
		ts:=r.Timestamp
		if ts==""{ts="-"}
		status:=r.Status
		if r.Deleted{status+="(deleted)"}
		if _,e:=fmt.Fprintf(dst,"%-38s %-12s %10d %-30s %s\n",r.VersionID,status,r.Size,ts,r.ETag);e!=nil{return e}
	}
	return flush()
}
