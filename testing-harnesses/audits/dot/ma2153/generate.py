from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) authCheckClosure(');b=s.index('func (s *Store) authInvalidate()',a)
q=s[a:b]
old='''if rec.Form == authFormRep && rec.Root != nil {
		cl, err := s.repClosureOf(rec.Root)
		if err != nil {
			return err
		}
		if err := authRepBasesMatch(rec, cl); err != nil {
			return err
		}
	}
	chunks, err := s.authRecordChunks(rec)
	if err != nil {
		return err
	}'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2153Mode.Load()
    if mode&1!=0 && rec.Form!=authFormRep {
        for _,c:=range rec.Pieces {
            s.mpin(c.SHA)
            if n,err:=s.casStat(c.SHA); err!=nil||n!=c.Len {
                return fmt.Errorf("%w: component %x is not durable",errAuthMissing,c.SHA[:6])
            }
        }
        return nil
    }
    var chunks []chunkRef
    if rec.Form == authFormRep && rec.Root != nil {
        cl, err := s.repClosureOf(rec.Root)
        if err != nil {return err}
        if err := authRepBasesMatch(rec, cl); err != nil {return err}
        if mode&2!=0 {chunks=cl.chunks}
    }
    if mode&2==0 || rec.Form!=authFormRep || rec.Root==nil {
        var err error
        chunks,err=s.authRecordChunks(rec)
        if err!=nil {return err}
    }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2153Mode atomic.Int32\n')
