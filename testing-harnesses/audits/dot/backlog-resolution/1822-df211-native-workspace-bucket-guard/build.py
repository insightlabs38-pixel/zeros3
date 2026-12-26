from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) createBucketAt(')
b=s.index('// ListBuckets',a)
f=s[a:b]
f=f.replace('func (s *Store) createBucketAt(name string, createdAt time.Time) error {','''func (s *Store) createBucketAt(name string, createdAt time.Time) error {
	_,_,err:=s.createBucketAtResult(name,createdAt)
	return err
}

// createBucketAtResult also reports the exact created/existing incarnation.
// Ordinary callers retain their idempotent creation contract.
func (s *Store) createBucketAtResult(name string,createdAt time.Time)(bool,time.Time,error) {''')
f=f.replace('return fmt.Errorf("invalid bucket name")','return false,time.Time{},fmt.Errorf("invalid bucket name")')
f=f.replace('if _, exists := s.buckets[name]; exists {\n\t\treturn nil','if old := s.buckets[name]; old!=nil {\n\t\treturn false,old.createdAt,nil')
f=f.replace('return err','return false,time.Time{},err',2) # two actual errors after wrapper? correct below
# wrapper must return only error; second error handling must return triplet
f=f.replace('_,_,err:=s.createBucketAtResult(name,createdAt)\n\treturn false,time.Time{},err','_,_,err:=s.createBucketAtResult(name,createdAt)\n\treturn err')
f=f.replace('if _, err := s.appendMutationFrameLocked(recordTypeCreateBucket, payload); err != nil {\n\t\treturn err','if _, err := s.appendMutationFrameLocked(recordTypeCreateBucket, payload); err != nil {\n\t\treturn false,time.Time{},err')
f=f.replace('s.nsMetadataDebtApplied()\n\treturn nil','s.nsMetadataDebtApplied()\n\treturn true,createdAt,nil')
s=s[:a]+f+s[b:]
a='''func (s *Store) deleteBucket(name string) error {
	s.commitMu.Lock()'''
b='''func (s *Store) deleteBucket(name string) error { return s.deleteBucketIfAt(name,nil) }

// deleteBucketIfAt avoids cleaning up a different ordinary bucket incarnation.
func (s *Store) deleteBucketIfAt(name string,expect *time.Time) error {
	s.commitMu.Lock()'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	b, ok := s.buckets[name]
	if !ok {
		return errNoSuchBucket
	}
	if b.count > 0 {'''
b='''	b, ok := s.buckets[name]
	if !ok {
		return errNoSuchBucket
	}
	if expect!=nil&&!b.createdAt.Equal(*expect){return errVolumeConflict}
	if b.count > 0 {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	roots  *rootTxn                       // Roots and the conditions on roots, staged
}'''
b='''	roots  *rootTxn                       // Roots and the conditions on roots, staged
	workspaceBucket string               // internal workspace fork reservation
	workspaceCreated time.Time           // exact current bucket incarnation
}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	if err := p.conditions(req.If); err != nil {
		return err
	}
	if err := req.roots.reserve();'''
b='''	if req.workspaceBucket!="" {
		s.mu.Lock()
		b:=s.buckets[req.workspaceBucket]
		bad:=b==nil||b.versions||!b.createdAt.Equal(req.workspaceCreated)
		for _,u:=range s.uploads {if u.bucket==req.workspaceBucket {bad=true;break}}
		s.mu.Unlock()
		if bad {return fmt.Errorf("%w: workspace bucket has another incarnation, versions or active uploads",errTransactionCond)}
	}
	if err := p.conditions(req.If); err != nil {
		return err
	}
	if err := req.roots.reserve();'''
assert s.count(a)==1;s=s.replace(a,b)
a='''			t.If, t.Do = append(t.If, TransactionCondition{Empty: place}), append(t.Do, TransactionChange{RestorePrefix: place, Snapshot: m.ID})'''
b='''			t.Do = append(t.Do, TransactionChange{RestorePrefix: place, Snapshot: m.ID})'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	if len(snaps) > 0 {
		if err := s.CreateBucket(bucket); err != nil {
			return nil, err
		}
	}
	fireTestHook(hookWorkspaceForked)
	done, err := s.Transact(ctx, t)
	if err != nil {
		if len(snaps) > 0 {
			s.DeleteBucket(bucket) // refuses one that got objects
		}
		return nil, err
	}'''
b='''	created:=false
	if len(snaps) > 0 {
		at:=time.Now().UTC()
		if err:=s.submitSerialMutation(func() error {
			var e error
			created,t.workspaceCreated,e=s.createBucketAtResult(bucket,at)
			return e
		});err!=nil{return nil,err}
		// A workspace claims its whole bucket, never just the member
		// prefixes. Empty interrupted-fork buckets remain replayable.
		t.workspaceBucket=bucket
		t.If=append(t.If,TransactionCondition{Empty:"s3://"+bucket+"/"})
	}
	fireTestHook(hookWorkspaceForked)
	done, err := s.Transact(ctx, t)
	if err != nil {
		if created {
			s.submitSerialMutation(func()error{return s.deleteBucketIfAt(bucket,&t.workspaceCreated)})
		}
		return nil, err
	}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	if b := workBucket + series; s.HeadBucket(b) == nil {
		if err := s.ownEmpty(b, nil); err != nil {'''
b='''	if b := workBucket + series; slices.ContainsFunc(c.Members,func(m CaptureMember)bool{return m.Kind=="snapshot"&&m.Bucket==b})&&s.HeadBucket(b) == nil {
		if err := s.ownEmpty(b, nil); err != nil {'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
