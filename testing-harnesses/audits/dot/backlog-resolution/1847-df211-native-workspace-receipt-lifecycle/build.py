from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
bt=chr(96)
a='\tOperation  string          '+bt+'json:"operation"'+bt+'\n\tCreated    time.Time'
b='\tOperation  string          '+bt+'json:"operation"'+bt+'\n\tRequestSHA string          '+bt+'json:"request_sha256,omitempty"'+bt+' // exact operation binding for records that have it\n\tCreated    time.Time'
assert s.count(a)==1;s=s.replace(a,b)
a='''	if r.Version != captureVersion {
		return nil, fmt.Errorf("capture: record version %d is not supported (this build reads %d)", r.Version, captureVersion)
	}
	plan := make([]CaptureMember, len(r.Members))'''
b='''	if r.Version != captureVersion {
		return nil, fmt.Errorf("capture: record version %d is not supported (this build reads %d)", r.Version, captureVersion)
	}
	if r.RequestSHA!="" {
		if _,err:=decodeHexSHA256(r.RequestSHA);err!=nil{return nil,capErr("record request identity is damaged")}
	}
	plan := make([]CaptureMember, len(r.Members))'''
assert s.count(a)==1;s=s.replace(a,b)
a='''// captureFork makes a workspace (req.Fork), or returns the one that the same operation made.
func (s *Store) captureFork'''
b='''// captureForkRequestSHA binds the requested selection and source spelling,
// not the later resolved source generation. Only is a set in captureFork.
func captureForkRequestSHA(req *CaptureRequest)(string,error) {
	q:=*req
	f:=*req.Fork
	f.Only=slices.Clone(f.Only)
	slices.Sort(f.Only)
	f.Only=slices.Compact(f.Only)
	q.Fork=&f
	b,err:=json.Marshal(q)
	if err!=nil{return "",err}
	x:=sha256.Sum256(b)
	return hex.EncodeToString(x[:]),nil
}

// captureFork makes a workspace (req.Fork), or returns the one that the same operation made.
func (s *Store) captureFork'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	if have, err := s.CaptureAt(req.Series, 0, false); err == nil && have.Operation == req.Operation {
		have.Present = true
		return have, nil
	} else if !errors.Is(err, errNoSuchFileTree) {'''
b='''	digest,err:=captureForkRequestSHA(req)
	if err!=nil{return nil,err}
	if have, err := s.CaptureAt(req.Series, 0, false); err == nil && have.Operation == req.Operation {
		if have.Fork==nil||have.RequestSHA!=""&&have.RequestSHA!=digest {
			return nil,fmt.Errorf("%w: workspace operation has a different request",errTransactionCond)
		}
		have.Present = true
		return have, nil
	} else if !errors.Is(err, errNoSuchFileTree) {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		Operation: req.Operation, Created: time.Now().UTC(), Declared: req.Declared, Fork: &CaptureFork{Of: from.name, Commitment: c.Commitment}}'''
b='''		Operation: req.Operation, RequestSHA:digest, Created: time.Now().UTC(), Declared: req.Declared, Fork: &CaptureFork{Of: from.name, Commitment: c.Commitment}}'''
assert s.count(a)==1;s=s.replace(a,b)
# The receipt belongs only to the initial fork operation.
a='if have.Fork==nil||have.RequestSHA!=""&&have.RequestSHA!=digest {'
assert s.count(a)==1;s=s.replace(a,'if have.Generation!=1||have.Fork==nil||have.RequestSHA!=""&&have.RequestSHA!=digest {')
for a in [
 '\trec.Name, rec.Series, rec.Generation, rec.Operation, rec.Of = req.Name, req.Series, 1, req.Operation, req.Of',
 '\trec.Generation, rec.Operation, rec.Created, rec.Declared, rec.Of, rec.Restores = head.Generation+1, req.Operation, time.Now().UTC(), req.Declared, "", to.name',
 '\trec.Generation, rec.Operation, rec.Created, rec.Declared, rec.Of, rec.Restores = head.Generation+1, req.Operation, time.Now().UTC(), req.Declared, "", ""',
]:
 assert s.count(a)==1;s=s.replace(a,a+'\n\trec.RequestSHA=""')
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
