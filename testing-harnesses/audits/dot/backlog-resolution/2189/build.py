from pathlib import Path
base=Path('/tmp/zs-base223/zeros3.go').read_text();d=Path('/tmp/zs-resume/studies/2189');h=(d/'sem.go.txt').read_text();s=base
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
i=s.index('type ArrayCheckResult struct')
s=s[:i]+h+'\n'+s[i:]
rep('''	Digest   string   `json:"elements_sha256,omitempty"` // of all elements in C order, little endian, as numpy's tobytes() gives them''','''	Digest   string   `json:"elements_sha256,omitempty"` // of all elements in C order, little endian, as numpy's tobytes() gives them
	MerkleRoot string `json:"elements_merkle_root,omitempty"`
	MerkleScheme string `json:"elements_merkle_scheme,omitempty"`
	MerklePages int64 `json:"merkle_pages,omitempty"`
	MerkleSpoolBytes int64 `json:"merkle_spool_write_bytes,omitempty"`''')
rep('''func (s *Store) arrayCheck(tree string, gen uint64, root string, digest, units bool) (*ArrayCheckResult, error) {
	f, err := s.arrayOpen''','''func (s *Store) arrayCheck(tree string, gen uint64, root string, digest, units bool) (*ArrayCheckResult, error) {
	return s.arrayCheckMode(tree,gen,root,digest,units,false)
}
// ArrayCheckMerkle computes the distinct versioned semantic commitment, not
// a substitute for the optional legacy SHA256.
func (s *Store) ArrayCheckMerkle(tree string,gen uint64,root string,digest bool)(*ArrayCheckResult,error){
	return s.arrayCheckMode(tree,gen,root,digest,true,true)
}
func (s *Store) arrayCheckMode(tree string,gen uint64,root string,digest,units,merkle bool)(*ArrayCheckResult,error){
	f, err := s.arrayOpen''')
rep('''		if digest && len(it.Problems) == 0 {
			h := sha256.New()''','''		if merkle && len(it.Problems)==0{
			it.MerkleRoot,it.MerklePages,it.MerkleSpoolBytes,err=f.semanticMerkle(a,cells)
			if err!=nil{return err}
			it.MerkleScheme="Z3SM1"
		}
		if digest && len(it.Problems) == 0 {
			h := sha256.New()''')
rep('''	case "GET check":
		if err := query("digest"); err != nil {''','''	case "GET check":
		if err := query("digest","merkle"); err != nil {''')
rep('''		digest := q.flag("digest")
		if q.err != nil {
			return nil, q.err
		}
		return volReply(s.ArrayCheck(id, gen, at, digest))''','''		digest,merkle := q.flag("digest"),q.flag("merkle")
		if q.err != nil {
			return nil, q.err
		}
		if merkle{return volReply(s.ArrayCheckMerkle(id,gen,at,digest))}
		return volReply(s.ArrayCheck(id, gen, at, digest))''')
rep('check [-digest] TREE [PATH]            decode every stored chunk; -digest: SHA-256 of all elements in C order','check [-digest] [-merkle] TREE [PATH]  decode every stored chunk; SHA-256 or versioned sparse Merkle commitment')
rep('''	digest := f.Bool("digest", false, "check: SHA-256 of all elements")''','''	digest := f.Bool("digest", false, "check: SHA-256 of all elements")
	merkle := f.Bool("merkle", false, "check: versioned sparse semantic Merkle root (not whole-element SHA-256)")''')
rep('''q("tree", id, "generation", g, "path", argAt(1), "digest", *digest)''','''q("tree", id, "generation", g, "path", argAt(1), "digest", *digest,"merkle",*merkle)''')
(d/'modified.go').write_text(s)
