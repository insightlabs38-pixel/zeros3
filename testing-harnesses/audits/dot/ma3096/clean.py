from pathlib import Path
import hashlib,sys
raw=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=raw.decode()
a='''all := make([]segRecord, 0, len(recs)+1)
	all = append(all, recs...)
	ref := &segUnitRef{}
	all = append(all, segRecord{sum: sha256.Sum256(data), data: data, unit: ref})'''
b='''ref := &segUnitRef{}
	// The root batch owns this roster and reserved the last slot for
	// the unit. The accepted record order is unchanged.
	all := append(recs, segRecord{sum: sha256.Sum256(data), data: data, unit: ref})'''
assert s.count(a)==1;s=s.replace(a,b)
a='''var segRecs []segRecord
	for _, it := range items {
		segRecs = append(segRecs, it.r.seg...)
	}
	var first uint64
	var err error
	if s.txnOn() {
		// One barrier: the members' records and the unit, in one segment commit (section 4e).'''
b='''txn := s.txnOn()
	nSeg := 0
	for _, it := range items {
		nSeg += len(it.r.seg)
	}
	var segRecs []segRecord
	if nSeg != 0 || txn {
		capSeg := nSeg
		if txn {
			capSeg++ // commitTxn appends the unit to this private roster.
		}
		segRecs = make([]segRecord, 0, capSeg)
		for _, it := range items {
			segRecs = append(segRecs, it.r.seg...)
		}
	}
	var first uint64
	var err error
	if txn {
		// One barrier: the members' records and the unit, in one segment commit (section 4e).'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
