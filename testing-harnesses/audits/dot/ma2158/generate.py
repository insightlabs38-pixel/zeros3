from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) authCheckClosure(');b=s.index('func (s *Store) authInvalidate()',a)
q=s[a:b]
start=q.index('if rec.Form == authFormRep && rec.Root != nil {')
end=q.index('for _, c := range chunks {',start)
q=q[:start]+'''if rec.Form != authFormRep {
        // Pieces already carry typed digests. Keep pin-before-stat and
        // validate the declared length of every piece in order.
        for _, c := range rec.Pieces {
            s.mpin(c.SHA)
            if n, err := s.casStat(c.SHA); err != nil || n != c.Len {
                return fmt.Errorf("%w: component %x is not durable", errAuthMissing, c.SHA[:6])
            }
        }
        return nil
    }
    cl, err := s.repClosureOf(rec.Root)
    if err != nil {
        return err
    }
    if rec.Root != nil {
        if err := authRepBasesMatch(rec, cl); err != nil {
            return err
        }
    }
    '''+q[end:].replace('for _, c := range chunks {','for _, c := range cl.chunks {',1)
p.write_text(s[:a]+q+s[b:])
