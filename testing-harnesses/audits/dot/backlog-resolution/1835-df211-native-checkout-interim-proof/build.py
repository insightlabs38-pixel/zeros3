from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''// diskStamp is how a file looked when it was known to hold a generation.
type diskStamp struct {'''
b='''// diskNeedsCompare is an interim receipt's explicit non-proof. Old
// readers also compare rather than trust it because only ctime differs.
// A complete native comparison writes the ordinary real stamp again.
const diskNeedsCompare = math.MinInt64

// diskStamp is how a file looked when it was known to hold a generation.
type diskStamp struct {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''			same = *rc.File == *st
			x := *rc.File'''
b='''			same = *rc.File == *st && rc.File.Ctime!=diskNeedsCompare
			x := *rc.File'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func (j *diskJob) record(rc *diskReceipt) (err error) {
	rc.New, rc.Edits = false, nil
	if rc.File, err = diskSettled(j.out); err != nil {
		return err
	}
	if err := cmp.Or(rc.write(j.receipt), diskPoint("recorded")); err != nil {'''
b='''func (j *diskJob) record(rc *diskReceipt) error {return j.recordState(rc,true)}

func (j *diskJob) recordState(rc *diskReceipt,compared bool) (err error) {
	rc.New, rc.Edits = false, nil
	if rc.File, err = diskSettled(j.out); err != nil {
		return err
	}
	if !compared {rc.File.Ctime=diskNeedsCompare}
	if err := cmp.Or(rc.write(j.receipt), diskPoint("recorded")); err != nil {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	if err := j.record(rc); err != nil {
		return nil, err
	}
	j.stage.Close()'''
b='''	// Replaying recorded edits is not a proof of untouched ranges. If
	// another interruption happens before checkoutDisk's full comparison,
	// the interim receipt must not become a trusted starting generation.
	if err := j.recordState(rc,false); err != nil {
		return nil, err
	}
	j.stage.Close()'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
