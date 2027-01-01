# integrate.py MINE R246 R245 R244 OUT : combine zeros3.go of the four branches over the pin; refuses what it does not know
import subprocess,re,sys,os
R='/home/user/zeros3'; W=os.path.dirname(os.path.abspath(sys.argv[0]))+'/m/'
H='// '+'='*77+'\n'
def show(ref): return subprocess.run(['git','show',ref+':zeros3.go'],cwd=R,capture_output=True,text=True,check=True).stdout
def lift(s,sec):
    i=s.find(H+'// '+sec+'. ')
    if i<0: raise SystemExit('no section '+sec)
    j=s.index(H+'// 17. Lifecycle',i)
    return s[:i]+s[j:], s[i:j]
def commit(s):
    i=s.index('// RecordsCommit applies a batch to the head'); j=s.index('// ---- differences ------',i)
    return s[:i]+'//@COMMIT@\n\n'+s[j:], s[i:j]
def merge(cur,base,new,rules):
    for n,t in (('a',cur),('b',base),('c',new)): open(W+n,'w').write(t)
    r=subprocess.run(['git','merge-file','-p','--diff3',W+'a',W+'b',W+'c'],capture_output=True,text=True)
    used=[]
    def f(m):
        o,b,t=m[1],m[2],m[3]
        for k,(pat,fn) in enumerate(rules):
            if pat in o or pat in t:
                used.append(k); return fn(o,b,t)
        raise SystemExit('UNKNOWN CONFLICT\n'+m[0][:3000])
    out=re.sub(r'<<<<<<< [^\n]*\n(.*?)\|\|\|\|\|\|\| [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n',f,r.stdout,flags=re.S)
    print('conflicts resolved:',len(used),used)
    return out
union=lambda o,b,t:o+t
def feats(o,b,t): # a line of "x != aFeature &&" each: keep all names
    names=lambda s:re.findall(r'x != (\w+)',s)
    add=[n for n in names(t) if n not in names(o)]
    i=max(o.rfind(' {\n'),0)
    return o[:i]+''.join(' && x != '+n for n in add)+o[i:]
base=show('fb8fe564'); base,_=commit(base)
mine,r246,r245,r244=[show(x) for x in sys.argv[1:5]]
mine,_=commit(mine); r246,C=commit(r246)
cur=merge(mine,base,r246,[
 ('case "POST merge":',union),
 ('need := map[string]int',lambda o,b,t:o.replace('"show": 1, ','"show": 1, "revert": 1, ',1)),
])
r245,s245=lift(r245,'16zz7'); r245,_=commit(r245)
cur=merge(cur,base,r245,[
 ('need := map[string]int',lambda o,b,t:t[:t.index('\tneed := ')]+o),
 ('creates := cmd == "create"',lambda o,b,t:t),
 ('queryPages(query',lambda o,b,t:t),
 ('func recordsCaller(',lambda o,b,t:t),
])
r244,s244=lift(r244,'16zz6'); r244,_=commit(r244)
cur=merge(cur,base,r244,[
 ('x != authZN7Feature',feats),
 ('x != packBlockedFeature',feats),
 ('x != volumeFeature',feats),
 ('"index-list": true',union),
 ('case "GET index-list"',lambda o,b,t:o.replace('\tcase "GET diff":\n','')+t),
 ('"index-")',union),
 ('errIndex',union),
 ('s.recFeatures(r)',lambda o,b,t:o), # DF246 gathers the features of a root in one place: the typed one goes there below
])
def sub(a,b,n=1):
    global cur
    if cur.count(a)!=n: raise SystemExit('PATTERN %d: %s'%(cur.count(a),a))
    cur=cur.replace(a,b)
# the commit: DF246's plan and apply below DF244's recApply, with DF245's refusal and its base for a rebuild
i=C.index('\tdefer rd.Close()\n'); j=C.index('// succeed returns the generation after r')
C=C[:i]+'''	defer rd.Close()
	if err := rd.root.plain(b.index); err != nil {
		return nil, err
	}
	if b.Expect != 0 && b.Expect != rd.root.Gen {
		return nil, fmt.Errorf("%w: the head is %d, the batch is for %d", errRecordsConflict, rd.root.Gen, b.Expect)
	}
	return s.recApply(rd, b, nil)
}

// plain refuses ordinary batches on what they would spoil: a typed collection, whose rows would not be checked, and (index: this
// batch is not its own) an index.
func (r *RecordsRoot) plain(index bool) error {
	if r.Schema > 0 {
		return fmt.Errorf("%w: change it by typed batches", errRecordsTyped)
	}
	if _, _, is := idxNoteParse(r.Note); is && !index {
		return fmt.Errorf("%w: %s", errIndexRecords, r.ID)
	}
	return nil
}

// recTyped is what the root of a typed collection says of its schema and rows (section 16zz6).
type recTyped struct {
	schema uint32
	hash   [32]byte
	rows   int64
}

// recApply makes the generation after the one rd reads, the head, by a batch that was checked. Held: the collection's lock.
func (s *Store) recApply(rd *RecordsReader, b *RecordBatch, typed *recTyped) (*RecordBatchResult, error) {
	head := rd.root
	from := head
	if b.over != nil {
		from = b.over
	}
	p, err := s.recPlan(from.tree, b.Ops)
	if err != nil {
		return nil, err
	}
	if !p.changes {
		return &RecordBatchResult{Root: head}, nil
	}
	st := VolumeCommitStats{}
	k := s.newVolSink(p.size, &st)
	defer k.abort()
	r := head.succeed(b.Note)
	r.tree, r.Records, r.KeyBytes, r.ValueBytes = from.tree, from.Records, from.KeyBytes, from.ValueBytes
	if typed != nil {
		r.Schema, r.SchemaHash, r.Rows = typed.schema, typed.hash, typed.rows
	}
	if err := p.apply(s, k, r); err != nil {
		return nil, err
	}
	if err := k.flush(); err != nil {
		return nil, err
	}
	if err := s.recPublish(r); err != nil {
		return nil, err
	}
	c := &p.RecordsChanged
	return &RecordBatchResult{Root: r, Committed: true, Put: c.Put, New: c.New, Unchanged: c.Unchanged, Deleted: c.Deleted, Absent: c.Absent,
		NodesNew: st.NodesNew, NodeBytes: st.NodeBytes, ChunksNew: st.BlocksNew, ChunkBytes: st.BlockBytes}, nil
}

'''+C[j:]
sub('//@COMMIT@\n\n',C)
i=cur.index(H+'// 16zz5. Host budgets'); k=cur.index(H+'// 17. Lifecycle',i)
cur=cur[:k]+s244+s245+cur[k:]
# a batch in a transaction is refused where a batch alone is
sub('''	if len(q.Batch) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
''','''	if len(q.Batch) > 0 {
		if err := cmp.Or(ctx.Err(), next.plain(false)); err != nil {
			return err
		}
''')
sub('''func (s *Store) recFeatures(*RecordsRoot) error { return s.ensureFeature(recFeature) }
''','''func (s *Store) recFeatures(r *RecordsRoot) error {
	if r.Schema > 0 {
		if err := s.ensureFeature(recTypedFeature); err != nil {
			return err
		}
	}
	return s.ensureFeature(recFeature)
}
''')
# the caller of the commands sends the body as it is at each call, for the pages of a query
exec(open(os.path.dirname(W[:-1])+'/caller.py').read())
open(sys.argv[5],'w').write(cur)
