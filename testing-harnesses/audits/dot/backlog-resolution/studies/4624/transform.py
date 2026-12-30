def transform(s):
 old='Offset,Size,Held int64;Mode,Links uint16;'
 new='Offset,Size,Held,MtimeSeconds int64;MtimeNanos uint32;Mode,Links uint16;'
 assert s.count(old)==1;s=s.replace(old,new)
 old='v.Size=int64(sz);v.Held=int64(held);mode:=v.Mode&0xf000'
 new='v.Size=int64(sz);v.Held=int64(held);if v2{v.MtimeSeconds=int64(u(z[40:]));v.MtimeNanos=u32(z[64:])}else{v.MtimeSeconds=int64(u32(z[24:]));v.MtimeNanos=u32(z[28:])};if v.MtimeNanos>=1000000000{return bad("mtime nanoseconds")};mode:=v.Mode&0xf000'
 assert s.count(old)==1;s=s.replace(old,new);return s
