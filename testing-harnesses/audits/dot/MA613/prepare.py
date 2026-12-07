import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='9b774d0e1465565e78b5880bcd1f0ec6a31354227e4cb375aaeea4145a72f780'
s=s.decode()
old="""	type auditWorker struct {
		pack packHandles
		buf  []byte
	}
	parallelForState(len(aud), maintWorkers(), 64, func() *auditWorker { return &auditWorker{} },"""
new="""	type auditWorker struct {
		pack   packHandles
		buf    []byte
		record packDataScratch165
	}
	parallelForState(len(aud), maintWorkers(), 64, func() *auditWorker {
		// The decoder copies the closure into independently owned rows.
		// Neither a borrowed packed record nor its decoded bytes escape.
		w := &auditWorker{}
		w.record.limit = 4096
		w.pack.data165 = &w.record
		return w
	},"""
assert s.count(old)==1
pathlib.Path(sys.argv[2]).write_text(s.replace(old,new))
