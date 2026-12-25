# resolves DF184 on ours: both fields, both commands, one way for groups larger than a unit; budgets become 16zp
import sys,re
p=sys.argv[1]; t=open(p).read()
def sub(a,b,n=1):
    global t
    assert t.count(a)==n,(t.count(a),a[:90]); t=t.replace(a,b)
i=t.index("<<<<<<< ours\n\top "); j=t.index(">>>>>>> theirs\n",i)+len(">>>>>>> theirs\n")
t=t[:i]+"""	owner                bool // the bucket's owner moves it, others are refused meanwhile (section 16zn)
	op                   *operation // the delete's operation, whose identity the archived version takes
	row                  *journalArchivedVersionPayload // the archived version as another store kept it (section 15n2)
"""+t[j:]
i=t.index("<<<<<<< ours\n\tcase \"budgets\""); j=t.index(">>>>>>> theirs\n",i)+len(">>>>>>> theirs\n")
h=t[i:j]; ours=h[len("<<<<<<< ours\n"):h.index("=======\n")]
t=t[:i]+'\tcase "owner":\n\t\trunOwner(args)\n'+ours.replace("replica, budgets,","replica, owner, budgets,")+t[j:]
# groups: ours
sub("s.runRootGroup([]*rootCommitReq{r})","s.runRootCommits([]*rootCommitReq{r})")
sub("s.runRootGroup(batch[start:end])","s.runRootCommits(batch[start:end])")
i=t.index("// runRootGroup commits batch in order, in halves"); j=t.index("// runRootCommits commits batch with one journal write",i); t=t[:i]+t[j:]
sub("""//
// It reports false, with nothing done, if the frames do not fit into one publication unit, which is one record.
func (s *Store) runRootCommits(batch []*rootCommitReq) bool {""","func (s *Store) runRootCommits(batch []*rootCommitReq) {")
i=t.index("	if s.txnOn() && len(batch) > 1 {\n		size := txnFixedBytes"); j=t.index("	var segRecs []segRecord\n",i); t=t[:i]+t[j:]
i=t.index("func (s *Store) runRootCommits("); j=t.index("// commitObjectRootSerial disables",i)
f=t[i:j]; f=f.replace("\t\treturn true\n","\t\treturn\n"); assert f.rstrip().endswith("return true\n}"); f=f.rstrip()[:-len("\treturn true\n}")]+"}\n\n"; t=t[:i]+f+t[j:]
# numbers
i=t.index("// 16zn. Budgets"); j=t.index("// 16zn. Owners",i)
b=t[i:j].replace("// 16zn. Budgets","// 16zp. Budgets"); t=t[:i]+b+t[j:]
open(p,'w').write(t)
