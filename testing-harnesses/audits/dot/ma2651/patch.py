from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
def edit(l,r,f):
 global s
 lo=s.index(l);hi=s.index(r,lo)
 s=s[:lo]+f(s[lo:hi])+s[hi:]
def sub(m,a,b,n=1):
 assert m.count(a)==n,(a,m.count(a))
 return m.replace(a,b)
once('type syncDiscoveryResponse struct {','type syncDiscoveryResponse struct {\n\tNativeSourceRosters bool `json:"native_source_rosters,omitempty"`')
once('type nativeBatchEnvelope[T any] struct {','type nativeBatchEnvelope[T any] struct {\n\tRosters []json.RawMessage `json:"rosters,omitempty"`')
once('type nativeBatchObject struct {','type nativeBatchObject struct {\n\tWantRoster bool `json:"want_roster,omitempty"`')
once('type syncObjectDescriptor struct {','type syncObjectDescriptor struct {\n\tNativeRoster int `json:"native_roster,omitempty"`')
once('type nativeBatchWriter struct {','type nativeBatchWriter struct {\n\tcaptureRoster bool\n\ttypedRoster *syncObjectDescriptor')
once('	d.NativeIdentityBatch = true','	d.NativeIdentityBatch = true\n\td.NativeSourceRosters = true')
def descriptor(m):
 m=sub(m,'	writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{','	descriptor := syncObjectDescriptor{')
 return sub(m,'		Metadata: metadata, Chunks: chunks, NativeIdentityOnly: projectBatch,\n\t})','''		Metadata: metadata, Chunks: chunks, NativeIdentityOnly: projectBatch,
	}
	if captured,ok:=w.(*nativeBatchWriter);ok && captured.captureRoster {
		captured.typedRoster=&descriptor
		return
	}
	writeSyncJSON(w,http.StatusOK,descriptor)''')
edit('func (srv *Server) handleSyncDescribeObject','// rootRef identifies',descriptor)
once('type nativeBatchWriter struct {','''type nativeRosterHint struct{ n int; sample [3]syncChunkDescriptor }
type nativeRosterAnchor struct{ slot,index int; full syncObjectDescriptor }
type nativeRosterRender struct{ seen map[nativeRosterHint][]*nativeRosterAnchor }

// The three samples only restrict search. Equality of the full ordered
// list is required; cap the comparisons even for skewed sample buckets.
func (st *nativeRosterRender) row(reply *nativeBatchEnvelope[nativeBatchItem], i int,
	d syncObjectDescriptor) (nativeBatchItem,int,error) {
	const minLength=32
	var adjustment int
	chunks:=d.Chunks
	if len(chunks)>=minLength {
		if st.seen==nil {st.seen=make(map[nativeRosterHint][]*nativeRosterAnchor)}
		k:=nativeRosterHint{len(chunks),[3]syncChunkDescriptor{chunks[0],chunks[len(chunks)/2],chunks[len(chunks)-1]}}
		anchors:=st.seen[k]
		var a *nativeRosterAnchor
		for _,p:=range anchors {
			if slices.Equal(p.full.Chunks,chunks){a=p;break}
		}
		if a==nil {
			if len(anchors)<4 {st.seen[k]=append(anchors,&nativeRosterAnchor{slot:i,full:d})}
		} else {
			if a.index==0{
				wire,e:=json.Marshal(chunks)
				if e!=nil{return nativeBatchItem{},0,e}
				a.index=len(reply.Rosters)+1
				reply.Rosters=append(reply.Rosters,json.RawMessage(wire))
				first:=a.full; first.NativeRoster=a.index; first.Chunks=nil
				replacement,e:=json.Marshal(first)
				if e!=nil{return nativeBatchItem{},0,e}
				adjustment=len(wire)+len(replacement)-len(reply.Items[a.slot].Body)
				reply.Items[a.slot].Body=replacement
			}
			d.NativeRoster=a.index
			d.Chunks=nil
		}
	}
	wire,e:=json.Marshal(d)
	return nativeBatchItem{Status:http.StatusOK, Body:wire},adjustment+len(wire),e
}

type nativeBatchWriter struct {''')
def descHandler(m):
 m=sub(m,'		budget := maxNativeBatchBytes - 1024 - 64*len(items)','		var rosterOutput nativeRosterRender\n\t\tbudget := maxNativeBatchBytes - 1024 - 64*len(items)')
 m=sub(m,'			var captured nativeBatchWriter','			captured := nativeBatchWriter{captureRoster:item.WantRoster && !item.IdentityOnly}')
 return sub(m,'			budget -= len(captured.item.Body)','''			if captured.typedRoster!=nil {
				row,cost,e:=rosterOutput.row(&reply,i,*captured.typedRoster)
				if e!=nil{writeSyncError(w,http.StatusInternalServerError,"EncodeError","unable to encode the source roster");return}
				captured.item=row
				budget-=cost
			} else {
				budget -= len(captured.item.Body)
			}''')
edit('case nativeBatchDescribe:','case nativeBatchNegotiate:',descHandler)
def reader(m):
 m=sub(m,'	var desc syncObjectDescriptor','''	return nativeObjectDescriptionWithRosters(item,requested,nil)
}

func nativeObjectDescriptionWithRosters(item nativeBatchItem, requested nativeBatchObject, rosters [][]syncChunkDescriptor) (syncObjectDescriptor,error) {
	var desc syncObjectDescriptor''')
 m=sub(m,'	if desc.NativeIdentityOnly {','''	borrowed:=desc.NativeRoster!=0
	if borrowed{
		if !requested.WantRoster||desc.NativeRoster<1||desc.NativeRoster>len(rosters)||desc.NativeIdentityOnly||desc.Chunks!=nil{
			return desc,errors.New("invalid shared source roster reference")
		}
		desc.Chunks=rosters[desc.NativeRoster-1]
	}
	if desc.NativeIdentityOnly {''')
 return sub(m,'		c.SHA256 = digest','''		if borrowed {
			if c.SHA256!=digest{return desc,errors.New("noncanonical digest in shared source roster")}
		} else { c.SHA256 = digest }''')
edit('func nativeObjectDescription(', '// replicateNativeNamespace',reader)
once('func planNativeReplWindow(cfg namespaceReplicateConfig, dst syncDiscoveryResponse, w *nativeReplWindow)','func planNativeReplWindow(cfg namespaceReplicateConfig, srcInfo, dst syncDiscoveryResponse, w *nativeReplWindow)')
s=sub(s,'planNativeReplWindow(cfg, dst, w)','planNativeReplWindow(cfg, src, dst, w)',2)
def plan(m):
 m=sub(m,'	from, err := nativeBatchItems(cfg.Source, nativeBatchDescribe, source)','''	var from []nativeBatchItem
	var rosters [][]syncChunkDescriptor
	var err error
	if srcInfo.NativeSourceRosters && len(source)>1{
		for i:=range source {source[i].WantRoster=true}
		var r nativeBatchEnvelope[nativeBatchItem]
		r,err=nativeBatchCall[nativeBatchObject,nativeBatchEnvelope[nativeBatchItem]](cfg.Source,nativeBatchDescribe,source)
		if err==nil && (r.Version!=nativeBatchVersion||len(r.Items)!=len(source)||len(r.Rosters)>len(source)/2){
			err=errors.New("invalid source roster envelope")
		}
		if err==nil{
			from=r.Items
			rosters=make([][]syncChunkDescriptor,len(r.Rosters))
			for j,raw:=range r.Rosters{
				if e:=json.Unmarshal(raw,&rosters[j]);e!=nil||len(rosters[j])==0{err=errors.New("invalid shared source roster");break}
			}
		}
	} else {
		from,err=nativeBatchItems(cfg.Source,nativeBatchDescribe,source)
	}''')
 return sub(m,'nativeObjectDescription(item, source[i])','nativeObjectDescriptionWithRosters(item, source[i],rosters)')
edit('func planNativeReplWindow(', '// runNativeReplWindow',plan)
Path(sys.argv[2]).write_text(s)
