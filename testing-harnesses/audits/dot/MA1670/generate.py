from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type packWindows struct {'); b=s.index('// readAt reads n bytes at off',a)
q=s[a:b].replace('type packWindows struct {','type packWindows struct {\n\twindowBytes int64')
q=q.replace('start := off &^ (packWindowBytes - 1)\n\tend := max(start+packWindowBytes, off+n)','''size := int64(packWindowBytes)
	if w.windowBytes>0{size=w.windowBytes}
	start := off &^ (size - 1)
	end := max(start+size, off+n)''')
assert 'size := int64(packWindowBytes)' in q
s=s[:a]+q+s[b:]
oo='func (s *Store) loadManifestBytesV(id string, sha [32]byte, h *packHandles) ([]byte, bool, error) {'
assert s.count(oo)==1
s=s.replace(oo,oo+'''
	return s.loadManifestBytesWindows(id,sha,h,nil)
}

func (s *Store) loadManifestBytesWindows(id string, sha [32]byte, h *packHandles, w *packWindows) ([]byte, bool,error) {''')
a=s.index('func (s *Store) loadManifestBytesWindows');b=s.index('// readManifestSHA',a)
q=s[a:b];o='data, err := s.casReadH(sha, nil, h)'
assert q.count(o)==1
q=q.replace(o,'''var data []byte
		var err error
		if w==nil{data,err=s.casReadH(sha,nil,h)}else{data,err=s.casReadWin(sha,w)}''')
s=s[:a]+q+s[b:]
oo='func (s *Store) readVerifiedManifestAs(id string, wantSHA [32]byte, h *packHandles, refs, text bool) (manifestV1, error) {'
assert s.count(oo)==1
s=s.replace(oo+'''
	data, proven, err := s.loadManifestBytesV(id, wantSHA, h)''',oo+'''
	return s.readVerifiedManifestWindows(id,wantSHA,h,refs,text,nil)
}
func (s *Store) readVerifiedManifestWindows(id string,wantSHA [32]byte,h *packHandles,refs,text bool,w *packWindows)(manifestV1,error){
	data, proven, err := s.loadManifestBytesWindows(id, wantSHA, h,w)''')
oo='func (s *Store) manifestCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {'
assert s.count(oo)==1
s=s.replace(oo,'''var ma1670Size int64
var ma1670Reads,ma1670Hits,ma1670Bytes int64

'''+oo+'''
	return s.manifestCreatedAtWindows(obj,h,nil)
}
func (s *Store) manifestCreatedAtWindows(obj *objectEntry,h *packHandles,w *packWindows)(time.Time,error){''')
a=s.index('func (s *Store) manifestCreatedAtWindows');b=s.index('// HeadObject resolves',a)
q=s[a:b].replace('s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)','s.readVerifiedManifestWindows(obj.manifestUUID,obj.manifestSHA256,h,false,false,w)')
s=s[:a]+q+s[b:]
a=s.index('func (srv *Server) handleListObjectsV2');b=s.index('// xmlAppendListKey',a)
q=s[a:b].replace('''	h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)''','''	h := &packHandles{fds: &srv.store.fds}
	var windows *packWindows
	if ma1670Size>0 && len(page.contents)>=128 {
		windows=&packWindows{windowBytes:ma1670Size}
		defer func(){ma1670Reads+=windows.Reads;ma1670Hits+=windows.Hits;ma1670Bytes+=windows.Bytes}()
	}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAtWindows(obj.entry,h,windows)''')
assert 'windowBytes:ma1670Size' in q
s=s[:a]+q+s[b:]
p.write_text(s)
