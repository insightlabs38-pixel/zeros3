from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) CaptureTake(');b=s.index('\n}',a)+2
f=s[a:b]
old='''end := sync.OnceFunc(s.beginOp())
	defer end()'''
new='''digest,err:=captureOperationSHA("take",&req)
 if err!=nil{return nil,err}
 end := sync.OnceFunc(s.beginOp())
	defer end()'''
assert f.count(old)==1;f=f.replace(old,new)
old='''if err == nil && head.Operation == req.Operation {
		head.Present = true'''
new='''if err == nil && head.Operation == req.Operation {
        if !captureOperationMatches(head,digest){return nil,errCaptureRequestMismatch}
		head.Present = true'''
assert f.count(old)==1;f=f.replace(old,new)
old='Operation: req.Operation, Declared: req.Declared, Members: slices.Clone(req.Members)'
assert f.count(old)==1;f=f.replace(old,'Operation: req.Operation, RequestSHA:digest, Declared: req.Declared, Members: slices.Clone(req.Members)')
helper='''// A named request that already made the current capture cannot denote a
// different operation. Legacy records without a digest retain their reader
// and retry behavior. Initial fork's prior canonical set binding stays intact.
var errCaptureRequestMismatch = fmt.Errorf("%w: capture operation has a different request",errTransactionCond)

func captureOperationSHA(kind string,req *CaptureRequest)(string,error) {
 b,err:=json.Marshal(req);if err!=nil{return "",err}
 h:=sha256.New()
 io.WriteString(h,"zeros3 capture request v1\\x00")
 io.WriteString(h,kind)
 h.Write([]byte{0})
 h.Write(b)
 return hex.EncodeToString(h.Sum(nil)),nil
}

func captureOperationMatches(head *CaptureResult,digest string) bool {
 return head.RequestSHA=="" || head.RequestSHA==digest
}

'''
s=s[:a]+helper+f+s[b:]
def func_edit(sig,fn):
 global s
 a=s.index(sig);b=s.index('\n}',a)+2
 s=s[:a]+fn(s[a:b])+s[b:]
def revert(f):
 old='v := req.Revert\n\thead, err :=';new='v := req.Revert\n digest,err:=captureOperationSHA("revert",req);if err!=nil{return nil,err}\n head, err :='
 assert f.count(old)==1;f=f.replace(old,new)
 old='''if head.Operation == req.Operation {
		head.Present = true'''
 assert f.count(old)==1;f=f.replace(old,'''if head.Operation == req.Operation {
        if !captureOperationMatches(head,digest){return nil,errCaptureRequestMismatch}
		head.Present = true''')
 assert f.count('rec.RequestSHA = ""')==1
 return f.replace('rec.RequestSHA = ""','rec.RequestSHA = digest')
func_edit('func (s *Store) captureRevert(',revert)
def keep(f):
 old='rec := c.CaptureRecord'
 assert f.count(old)==1;f=f.replace(old,'digest,err:=captureOperationSHA("take",req);if err!=nil{return nil,err}\n '+old)
 assert f.count('rec.RequestSHA = ""')==1
 return f.replace('rec.RequestSHA = ""','rec.RequestSHA = digest')
func_edit('func (s *Store) captureKeep(',keep)
def apply(f):
 old='q := req.Apply\n\thead, err :=';new='q := req.Apply\n digest,err:=captureOperationSHA("apply",req);if err!=nil{return nil,err}\n head, err :='
 assert f.count(old)==1;f=f.replace(old,new)
 old='''if head.Operation == req.Operation && head.Applied != nil {
		head.Present = true
		return &CaptureApplied{Capture: head, Applied: head.Applied.Of, Members: []MemberMerge{}}, nil
	}'''
 new='''if head.Operation == req.Operation {
        if !captureOperationMatches(head,digest){return nil,errCaptureRequestMismatch}
        if head.Applied != nil {
		    head.Present = true
		    return &CaptureApplied{Capture: head, Applied: head.Applied.Of, Members: []MemberMerge{}}, nil
        }
	}'''
 assert f.count(old)==1;f=f.replace(old,new)
 assert f.count('rec.RequestSHA = ""')==1
 return f.replace('rec.RequestSHA = ""','rec.RequestSHA = digest')
func_edit('func (s *Store) captureApply(',apply)
def loop(f):
 old='if err == nil || ';assert f.count(old)==1
 return f.replace(old,'if err == nil || errors.Is(err,errCaptureRequestMismatch) || ')
func_edit('func (s *Store) CaptureRevert(',loop)
func_edit('func (s *Store) CaptureApply(',loop)
Path(sys.argv[2]).write_text(s)
