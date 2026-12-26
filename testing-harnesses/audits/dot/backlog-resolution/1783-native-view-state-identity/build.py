from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
anchor='// viewCut is the identity of what the members are.\n'
assert s.count(anchor)==1
s=s.replace(anchor,'''// ViewStateIdentity distinguishes exact logical namespace revisions from the
// physical identity of a pinned view. State ignores a snapshot's fresh UUID,
// timestamp and representation. It is not a proof, an event history or a
// substitute for NativeCut when reading a view.
type ViewStateIdentity struct {
	NativeCut string `json:"native_cut"`
	State string `json:"state"`
	Members []ViewStateMember `json:"members"`
}
type ViewStateMember struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	State string `json:"state"`
}
func viewStateString(h hash.Hash, v string) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:],uint64(len(v)))
	h.Write(b[:]);io.WriteString(h,v)
}
func viewStateRow(h hash.Hash,key string, id [16]byte, sum [32]byte,size int64, etag,ctype string) {
	viewStateString(h,key)
	h.Write(id[:]);h.Write(sum[:])
	var b [8]byte
	binary.BigEndian.PutUint64(b[:],uint64(size));h.Write(b[:])
	viewStateString(h,etag);viewStateString(h,ctype)
}
// ViewState reads one pinned local immutable view. Each snapshot row is
// checked by the same native decoding and catalog traversal as its
// descriptor; this identifies exact revisions, not their body availability.
func (s *Store) ViewState(ctx context.Context,id string) (*ViewStateIdentity,error) {
	if e:=ctx.Err();e!=nil{return nil,e}
	x,done,e:=s.views.use(id,nil);if e!=nil{return nil,e};defer done()
	defer s.beginRead()()
	out:=&ViewStateIdentity{NativeCut:x.lease.Record.Cut}
	ms:=slices.Clone(x.lease.Record.Members)
	if viewCut(ms)!=out.NativeCut{return nil,viewErr("inconsistent view cut")}
	slices.SortFunc(ms,func(a,b ViewMember)int{return strings.Compare(a.Name,b.Name)})
	all:=sha256.New();io.WriteString(all,"zeros3/view-state/v1\\x00")
	for _,m:=range ms {
		if e=ctx.Err();e!=nil{return nil,e}
		h:=sha256.New();io.WriteString(h,"zeros3/view-state-member/v1\\x00")
		viewStateString(h,m.Name);viewStateString(h,m.Kind)
		switch m.Kind {
		case "snapshot":
			viewStateString(h,m.Bucket);viewStateString(h,m.Prefix)
			c,e:=s.snapCatalogAt(m.ID);if e!=nil{return nil,e}
			var count int64
			if c!=nil {
				if c.id!=m.ID||c.bucket!=m.Bucket||c.prefix!=m.Prefix||hex.EncodeToString(c.commit[:])!=m.Commitment{return nil,fmt.Errorf("%w: snapshot %s changed",errVolumeConflict,m.ID)}
				e=s.snapRows(c,func(k string,r *snapRow)error{
					if e:=ctx.Err();e!=nil{return e}
					viewStateRow(h,k,r.man,r.sha,r.size,r.etag,r.ctype);count++;return nil
				})
				if e!=nil{return nil,e}
			} else {
				d,frame,e:=s.readSnapshotFrame(m.ID);if e!=nil{return nil,e}
				sum:=sha256.Sum256(frame)
				if d.SnapshotID!=m.ID||d.SourceBucket!=m.Bucket||d.SourcePrefix!=m.Prefix||hex.EncodeToString(sum[:])!=m.Commitment{return nil,fmt.Errorf("%w: snapshot %s changed",errVolumeConflict,m.ID)}
				for _,r:=range d.Entries {
					if e=ctx.Err();e!=nil{return nil,e}
					u,ok:=nsParseUUID(r.ManifestUUID);sum,e:=decodeHexSHA256(r.ManifestSHA256);if !ok||e!=nil{return nil,errSnapshotCorrupt}
					viewStateRow(h,r.Key,u,sum,r.Size,r.ETag,r.ContentType);count++
				}
			}
			if count!=m.Files{return nil,errSnapshotCorrupt}
			var b [8]byte;binary.BigEndian.PutUint64(b[:],uint64(count));h.Write(b[:])
		case "volume","tree":
			r,e:=s.typedRoot(ownRootKind(m.Kind),m.ID,m.Generation);if e!=nil{return nil,e}
			if hex.EncodeToString(r.commit[:])!=m.Commitment{return nil,fmt.Errorf("%w: %s changed",errVolumeConflict,m.ID)}
			viewStateString(h,m.ID);var b [8]byte;binary.BigEndian.PutUint64(b[:],m.Generation);h.Write(b[:]);h.Write(r.commit[:])
		default:return nil,viewErr("unknown member kind")
		}
		member:=h.Sum(nil);all.Write(member);out.Members=append(out.Members,ViewStateMember{m.Name,m.Kind,hex.EncodeToString(member)})
	}
	out.State=hex.EncodeToString(all.Sum(nil));return out,nil
}
'''+anchor)
Path(sys.argv[2]).write_text(s)
