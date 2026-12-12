package micromodel

const limit=128
type scratch struct{matches [limit]uint32}

//go:noinline
func old(s *scratch,input []uint32) []uint32 {
 borrowed:=s!=nil
 var local [limit]uint32
 ids:=local[:0]
 if borrowed{ids=s.matches[:0]}
 ids=append(ids,input...)
 if len(ids)==0{return nil}
 if borrowed{return ids}
 return append(ids[:0:0],ids...)
}

//go:noinline
func explicit(s *scratch,input []uint32) []uint32 {
 borrowed:=s!=nil
 var local [limit]uint32
 ids:=local[:0]
 if borrowed{ids=s.matches[:0]}
 ids=append(ids,input...)
 if len(ids)==0{return nil}
 if borrowed{return s.matches[:len(ids)]}
 out:=make([]uint32,len(ids))
 copy(out,ids)
 return out
}
