def transform(s):
 old='Version int;MetaCheck,SuperCRC,Groups,InodesPerGroup,FragmentsPerGroup uint32;'
 new='Version int;ByteOrder string;MetaCheck,SuperCRC,Groups,InodesPerGroup,FragmentsPerGroup uint32;'
 assert s.count(old)==1;s=s.replace(old,new)
 # MBR retains its independent mandatory little-endian layout. BSD label
 # uses its own magic/order rather than the eventual filesystem order.
 a=s.index('if bsdPartition>=0{label,e:=');z=s.index(';out.Base=base;out.LabelBytes=partN',a)
 t=s[a:z].replace('np:=int(u16(label[138:]))','lu,lu16:=u32,u16;if lu(label)!=0x82564557&&binary.BigEndian.Uint32(label)==0x82564557{lu,lu16=binary.BigEndian.Uint32,binary.BigEndian.Uint16};np:=int(lu16(label[138:]))')
 t=t.replace('u32(label','lu(label').replace('u16(label','lu16(label').replace('u32(p[4:])','lu(p[4:])').replace('u32(p)','lu(p)').replace('llu16','lu16')
 # replacement can accidentally change lu(...) since substring u32 not lu; no issue.
 s=s[:a]+t+s[z:]
 old='if u32(z[1372:])!=c.magic||c.version==2&&u(z[1000:])!=uint64(c.off){continue};n:=int64(u32(z[104:]))'
 new='''var order binary.ByteOrder;label:="";if binary.LittleEndian.Uint32(z[1372:])==c.magic{order=binary.LittleEndian;label="little"}else if binary.BigEndian.Uint32(z[1372:])==c.magic{order=binary.BigEndian;label="big"}else{continue};if c.version==2&&order.Uint64(z[1000:])!=uint64(c.off){continue};u,u32,u16=order.Uint64,order.Uint32,order.Uint16;out.ByteOrder=label;n:=int64(u32(z[104:]))'''
 assert s.count(old)==1;s=s.replace(old,new)
 return s
