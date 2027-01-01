from pathlib import Path
import sys,difflib
src=Path(sys.argv[1]).read_text();s=src
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
sub('transactionVersionAPI = 3 // 1: objects only (DF188); 2: file trees and volumes (DF204); 3: record collections (DF246)','transactionVersionAPI = 4 // 4: immutable subtree predicates; earlier request versions unchanged')
sub('Ranges []RecordsRange `json:"ranges,omitempty"`','Ranges []RecordsRange `json:"ranges,omitempty"`\n\t// Version 4: selected file-tree subtrees, including inode/link metadata, must equal Since.\n\tTreePaths []string `json:"tree_paths,omitempty"`')
sub('return len(c.Check) > 0 || len(c.Ranges) > 0 || c.Since != 0','return len(c.Check) > 0 || len(c.Ranges) > 0 || len(c.TreePaths) > 0 || c.Since != 0')
sub('func (q *TransactionRequest) needs() int {\n','func (q *TransactionRequest) needs() int {\n\tif slices.ContainsFunc(q.If, func(c TransactionCondition) bool { return len(c.TreePaths) > 0 }) { return 4 }\n')
sub('if c.Records != "" && c.keyed() {\n\t\t\tif c.Tree+c.Volume','''if c.Tree != "" && len(c.TreePaths) > 0 {
            if q.Version < 4 || c.Volume+c.Records+c.Object+c.Empty+c.ETag+c.VersionID+c.Prefix+c.Snapshot != "" || c.Exists != nil || c.Generation != 0 || !validSnapshotUUID(id) || c.Since == 0 || !rootCommitment(c.Commitment) || len(c.Check) != 0 || len(c.Ranges) != 0 {
                return txnErr("condition %d: tree_paths requires version 4, a tree and since, with optional commitment", i)
            }
            for _, path := range c.TreePaths { if _, err := ftSplit("tree condition", path); err != nil { return err } }
            facts, ranges = facts+1, ranges+len(c.TreePaths)
            continue
        }
        if c.Records != "" && c.keyed() {
            if len(c.TreePaths) != 0 || c.Tree+c.Volume''')
sub('conditions on more than %d keys or %d key ranges','conditions on more than %d keys or %d key ranges/tree paths')
sub('} else if d.Transaction < req.Version {\n\t\treturn res, errors.New("the server publishes no generations of trees and volumes in transactions")','} else if req.Version == 4 && d.Transaction < 4 {\n\t\treturn res, errors.New("the server does not check file-tree subtree conditions")\n\t} else if d.Transaction < req.Version {\n\t\treturn res, errors.New("the server publishes no generations of trees and volumes in transactions")')
sub('transaction_version must be 1, with trees and volumes at least 2, with record collections 3','transaction_version must be 1, with trees and volumes at least 2, with record collections 3, with tree_paths 4')
sub('since *RecordsReader\n}', 'since *RecordsReader\n\ttreeSince *FileTreeReader\n}')
# Check full raw inode membership in both cuts, using the proven reference's exact diff and resolved raw rows.
insert='''// ftChangedSubtrees checks immutable tree subtrees by the exact inode rows
// that differ; both namespace cuts are needed for removed and renamed links.
func (s *Store) ftChangedSubtrees(a, b *FileTreeReader, paths []string) (string, bool, error) {
    defer s.beginRead()()
    keys, err := s.ftDiffKeys(a.root, b.root)
    if err != nil { return "", false, err }
    aa, bb := ftNear{v:&a.st.view}, ftNear{v:&b.st.view}
    changed := map[uint64]bool{}
    for _, k := range keys {
        x, xok, e := aa.get(k); if e != nil { return "", false, e }
        y, yok, e := bb.get(k); if e != nil { return "", false, e }
        if xok != yok || !bytes.Equal(x,y) { changed[ftKeyIno(k)] = true }
    }
    found := errors.New("changed subtree inode")
    for _,path := range paths {
        x, e := a.st.stat(path); xok := e == nil
        if e != nil && !errors.Is(e, fs.ErrNotExist) && !errors.Is(e, syscall.ENOTDIR) { return "", false, e }
        y, e := b.st.stat(path); yok := e == nil
        if e != nil && !errors.Is(e, fs.ErrNotExist) && !errors.Is(e, syscall.ENOTDIR) { return "", false, e }
        if xok != yok || xok && x.Ino != y.Ino { return path,true,nil }
        if !xok || len(changed)==0 { continue }
        for _, rd := range []*FileTreeReader{a,b} {
            e = rd.st.walk(path, func(i FileTreeInfo) error { if changed[i.Ino] { return found }; return nil })
            if errors.Is(e,found) { return path,true,nil }; if e != nil { return "",false,e }
        }
    }
    return "",false,nil
}

func (c *rootCond) holdsTree(s *Store, r *FileTreeRoot) error {
    if c.treeSince == nil || r == nil || r.Gen < c.treeSince.root.Gen { return txnErr("tree condition has no retained base before the head") }
    rd, err := s.FileTreeOpenReader(r.Tree,r.Gen); if err != nil { return err }; defer rd.Close()
    if rd.root.commit != r.commit { return fmt.Errorf("%w: tree generation changed while checking", errTransactionCond) }
    path, changed, err := s.ftChangedSubtrees(c.treeSince,rd,c.TreePaths); if err != nil { return err }
    if changed { return fmt.Errorf("%w on tree %s@%d: subtree %q differs from generation %d",errTransactionCond,r.Tree,r.Gen,path,c.Since) }
    c.seen=r.commit;return nil
}

func (c *rootCond) lookTree(s *Store) error {
    head,err:=s.FileTreeOpenReader(c.Tree,0);if err!=nil{return err};defer head.Close()
    if c.Since>head.root.Gen { return txnErr("tree condition since is after head") }
    if c.treeSince,err=s.FileTreeOpenReader(c.Tree,c.Since);err!=nil{return err}
    if err:=composeCommitment(c.Commitment,c.treeSince.root.commit);err!=nil {return fmt.Errorf("%w: tree base %d: %v",errTransactionCond,c.Since,err)}
    return c.holdsTree(s,head.root)
}

'''
sub('// look is the first look at a condition on records.\nfunc (c *rootCond) look(s *Store) (err error) {','''// look is the first look at a selected-root condition.
'''+insert+'''func (c *rootCond) look(s *Store) (err error) {
    if len(c.TreePaths)>0 { return c.lookTree(s) }''')
sub('if err := a.c.holds(x.s, a.r); err != nil {\n\t\t\treturn err\n\t\t}', '''var err error
        if a.r.tree != nil { err = a.c.holdsTree(x.s,a.r.tree) } else { err = a.c.holds(x.s,a.r.rec) }
        if err != nil { return err }''')
sub('r *RecordsRoot\n}\n\n// reserveHeads', 'r *bundleRoot\n}\n\n// reserveHeads')
sub('rootCondAt{c, r.rec}', 'rootCondAt{c, r}')
sub('if c.since != nil {\n\t\t\tc.since.Close()\n\t\t}', 'if c.since != nil {\n\t\t\tc.since.Close()\n\t\t}\n\t\tif c.treeSince != nil { c.treeSince.Close() }')
Path(sys.argv[2]).write_text(s)
