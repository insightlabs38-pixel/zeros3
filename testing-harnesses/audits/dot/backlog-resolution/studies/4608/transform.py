def transform(s):
 old='Children []XFSChildReceipt;Target []byte}'
 new='Children []XFSChildReceipt;DirectoryBlocks []XFSDirBlockReceipt;Target []byte}'
 assert s.count(old)==1;s=s.replace(old,new)
 old='case 0x4000:if v.Format!=1||v.Size<6||v.Size>int64(len(fork)){return bad("shortform directory")};data:=fork[:v.Size]'
 new='''case 0x4000:if v.Format==2{if s[192]!=0||next>uint64(len(fork)/16)||next>uint64(maxRuns-runs){return bad("direct directory geometry")};if e:=xfsReadBlockDirectory(ctx,a,&v,fork,next,bs,uuid,fsbOffset,s[124],agblocks,maxRows);e!=nil{return v,e};runs+=int(next);break};if v.Format!=1||v.Size<6||v.Size>int64(len(fork)){return bad("shortform directory")};data:=fork[:v.Size]'''
 assert s.count(old)==1;s=s.replace(old,new)
 return s
