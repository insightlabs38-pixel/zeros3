#!/usr/bin/env python3
import sys
from pathlib import Path
base=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('paired','selected')
old='func (srv *Server) handleListObjectsV2('
a=base.index(old)
b=base.index('\n// =============================================================================',a)
fn=base[a:b]
i=fn.index('	if len(page.contents) > 0 {')
j=fn.index('	for _, cp := range page.commonPrefixes',i)
fn=fn[:i]+'''	if len(page.contents) > 0 {
		result.Contents = make([]xmlContent,len(page.contents))
	}
	if len(page.commonPrefixes) > 0 {
		result.CommonPrefixes = make([]xmlCommonPrefix,0,len(page.commonPrefixes))
	}
	if page.truncated {
		result.NextContinuationToken = encodeContinuationToken(page.lastConsumedKey)
	}
	if e:=srv.store.renderListContents163(result.Contents,page.contents,enc);e!=nil{
		writeS3Error(w,"InternalError",e.Error(),"/"+bucket)
		return
	}
'''+fn[j:]
lib='''// A bounded, request-local sort uses the locator for ordering hints only.
type listMetadataLocation163 struct {
	idx int
	pack int32
	off uint64
}
func listMetadataGroup163(s *Store, rows []listedObject) bool {
	if len(rows)<64{return false}
	st:=s.packSnap()
	packed, hot, shifts:=0,0,0
	for _, start := range [3]int{0,(len(rows)-8)/2,len(rows)-8} {
		var prior int32 = -1
		for _,r := range rows[start:start+8]{
			if s.mcache.peek(r.entry.manifestSHA256,r.entry.manifestUUID)!=nil{
				hot++
				if hot>=6{return false}
			}
			if loc,ok:=st.lookup(r.entry.manifestSHA256);ok{
				packed++
				if prior!=-1&&prior!=loc.pack{shifts++}
				prior=loc.pack
			}
		}
	}
	return packed>=21&&shifts>=9
}
func (s *Store) renderListContents163(dst []xmlContent, rows []listedObject, enc func(string)string) error {
	// Bound speculative work even when a whole wide page has scattered keys.
	const width=256
	var handle packHandles
	var h *packHandles
	if len(rows)>=16 {
		h=&handle
		defer h.close()
	}
	var mask []bool
	if len(rows)>=64 && len(s.packSnap().packs)>1 {
		// Cheap veto for consistently warm pages; each cold-looking window
		// still needs its own positive packed-locality evidence.
		allWarm:=true
		for from:=0;from<len(rows);from+=width{
			r:=rows[from].entry
			if s.mcache.peek(r.manifestSHA256,r.manifestUUID)==nil {allWarm=false;break}
		}
		if !allWarm {
			for from:=0;from<len(rows);from+=width{
				to:=min(from+width,len(rows))
				if listMetadataGroup163(s,rows[from:to]){
					if mask==nil { mask=make([]bool,(len(rows)+width-1)/width) }
					mask[from/width]=true
				}
			}
		}
	}
	var order []listMetadataLocation163
	render:=func(i int, stamp time.Time) {
		obj:=rows[i]
		dst[i]=xmlContent{Key:enc(obj.key),LastModified:iso8601(stamp),ETag:`"`+obj.entry.etag+`"`,Size:obj.entry.size,StorageClass:"STANDARD"}
	}
	if mask==nil {
		for i,obj:=range rows {
			t,e:=s.manifestCreatedAt(obj.entry,h)
			if e!=nil{return e}
			render(i,t)
		}
		return nil
	}
	for from:=0;from<len(rows);from+=width {
		to:=min(from+width,len(rows))
		page:=rows[from:to]
		if !mask[from/width] {
			for i,obj:=range page {
				t,e:=s.manifestCreatedAt(obj.entry,h)
				if e!=nil{return e}
				render(from+i,t)
			}
			continue
		}
		order=slices.Grow(order[:0],len(page))[:len(page)]
		st:=s.packSnap()
		for i,r:=range page {
			pos:=listMetadataLocation163{idx:i,pack:-1}
			if loc,ok:=st.lookup(r.entry.manifestSHA256);ok{pos.pack=loc.pack;pos.off=loc.off}
			order[i]=pos
		}
		slices.SortFunc(order,func(a,b listMetadataLocation163)int{
			if x:=cmp.Compare(a.pack,b.pack);x!=0{return x}
			if x:=cmp.Compare(a.off,b.off);x!=0{return x}
			return cmp.Compare(a.idx,b.idx)
		})
		limit,firstErr:=len(page),error(nil)
		for _,p:=range order{
			if p.idx>=limit{continue}
			t,e:=s.manifestCreatedAt(page[p.idx].entry,h)
			if e!=nil {limit,firstErr=p.idx,e;continue}
			render(from+p.idx,t)
		}
		if firstErr!=nil{return firstErr}
	}
	return nil
}
'''
if mode=='paired':
 prior=base[a:b].replace(old,'func (srv *Server) listPrior163(',1)
 fn=fn.replace(old,'func (srv *Server) listNew163(',1)
 fn='''var selected163 atomic.Int32
var openCount163 atomic.Int64
var countEnabled163=os.Getenv("MA163_OPEN_COUNT")!="off"
func (srv *Server) handleListObjectsV2(w http.ResponseWriter,bucket,rawQuery string){
	if selected163.Load()==0{srv.listPrior163(w,bucket,rawQuery);return}
	srv.listNew163(w,bucket,rawQuery)
}
'''+prior+fn
s=base[:a]+lib+'\n'+fn+base[b:]
if mode=='paired':
 i='func openPackMode(path string, cached bool) (*packFile, error) {'
 assert s.count(i)==1
 s=s.replace(i,i+'\nif countEnabled163{openCount163.Add(1)}',1)
sys.stdout.write(s)
