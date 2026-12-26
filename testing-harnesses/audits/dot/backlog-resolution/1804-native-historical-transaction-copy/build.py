from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
one('Copy         string `json:"copy,omitempty"`','Copy         string `json:"copy,omitempty"`\n\tSourceVersion string `json:"source_version,omitempty"` // of a single-object copy: exact visible version')
one('''		case verbs != 1:
			return txnErr("change %d needs one of put, copy, move, delete, copy_prefix, move_prefix, delete_prefix, restore_prefix", i)''','''		case verbs != 1:
			return txnErr("change %d needs one of put, copy, move, delete, copy_prefix, move_prefix, delete_prefix, restore_prefix", i)
		case c.SourceVersion!=""&&(c.Copy==""||!validSnapshotUUID(c.SourceVersion)):
			return txnErr("change %d: source_version needs a single-object copy and a visible UUID",i)''')
one('func (s *Store) stageVersionCopy(c *TransactionChange, dry bool) (*transactionPut, error) {','func (s *Store) stageVersionCopy(c *TransactionChange, dry,fresh bool) (*transactionPut, error) {')
one('src, e := s.lookupSource(b, k, "")','src, e := s.lookupSource(b, k, c.SourceVersion)')
one('''	m.ManifestUUID = newUUIDv7()
	m.VersionID = m.ManifestUUID
	m.CreatedAt = time.Now().UTC()
	p := &transactionPut{man: m, source: src}''','''	if !fresh{return &transactionPut{e:src,man:m,source:src},nil}
	m.ManifestUUID = newUUIDv7()
	m.VersionID = m.ManifestUUID
	m.CreatedAt = time.Now().UTC()
	p := &transactionPut{man: m, source: src}''')
one('''	case c.Copy != "" || c.Move != "":
		src := c.Copy + c.Move''','''	case c.Copy!=""&&c.SourceVersion!="":
		b,k,e:=transactionName(c.Copy,false);if e!=nil{return e}
		src,e:=p.s.lookupSource(b,k,c.SourceVersion);if e!=nil{return e}
		if c.IfMatch!=""&&!strings.EqualFold(strings.Trim(c.IfMatch,`"`),src.etag){return fmt.Errorf("%w: historical copy source changed",errTransactionCond)}
		if put==nil||put.source==nil||put.source.manifestUUID!=src.manifestUUID||put.source.manifestSHA256!=src.manifestSHA256{return fmt.Errorf("%w: historical copy source changed",errTransactionCond)}
		b,k,e=transactionName(c.To,false);if e!=nil{return e}
		fresh:=put.e.manifestUUID!=src.manifestUUID
		if p.s.keepsVersions(b)!=fresh{return txnErr("historical copy target versioning changed while staged; retry")}
		if e=p.write(b,k,put.e,nil);e!=nil{return e}
		if fresh{p.keys[nsKey(b,k)].directPut=true}
		return nil
	case c.Copy != "" || c.Move != "":
		src := c.Copy + c.Move''')
one('''			b, _, _ := transactionName(c.To, false)
			if s.keepsVersions(b) {
				puts[i], err = s.stageVersionCopy(c, req.DryRun)''','''			b, _, _ := transactionName(c.To, false)
			fresh:=s.keepsVersions(b)
			if fresh||c.SourceVersion!="" {
				puts[i], err = s.stageVersionCopy(c, req.DryRun,fresh)''')
one('''				if !req.DryRun {
					res.Objects = append(res.Objects, TransactionObject{Object: c.To, ETag: puts[i].e.etag, VersionID: puts[i].e.manifestUUID, Size: puts[i].e.size})
				}
				fireTestHook(hookTransactionCopyStaged)''','''				if !req.DryRun&&fresh {
					res.Objects = append(res.Objects, TransactionObject{Object: c.To, ETag: puts[i].e.etag, VersionID: puts[i].e.manifestUUID, Size: puts[i].e.size})
				}
				fireTestHook(hookTransactionCopyStaged)''')
one('''			if p.source != nil {
				b, k, _ := transactionName(req.Do[i].To, false)''','''			if p.source != nil {
				if p.e.manifestUUID==p.source.manifestUUID{continue} // ordinary historical alias, no new representation
				b, k, _ := transactionName(req.Do[i].To, false)''')
Path(sys.argv[2]).write_text(s)
