from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(t,a,b):
 if t.count(a)!=1:raise ValueError(a)
 return t.replace(a,b,1)
decl="(listType, prefix, delimiter, continuationToken, encodingType string, maxKeys int, err error)"
a=s.index("func parseListObjectsV2Query(")
z=s.index("\n// parseListPartsQuery",a)
t=s[a:z]
old='values, err := url.ParseQuery(rawQuery)\n\tif err != nil {'
t=one(t,old,'''values, err := url.ParseQuery(rawQuery)
  return parseListObjectsV2ValuesMA4782(values,err)
}

func parseListObjectsV2ValuesMA4782(values url.Values,parseErr error) '''+decl+''' {
 if parseErr != nil {''')
s=s[:a]+t+s[z:]
a=s.index('func (srv *Server) handleListObjectsV2(')
z=s.index('\n// xmlAppendListKey',a)
t=s[a:z]
old='listType, prefix, delimiter, continuationToken, encodingType, maxKeys, err := parseListObjectsV2Query(rawQuery)'
t=one(t,old,'''values,err:=url.ParseQuery(rawQuery)
  srv.handleListObjectsV2ValuesMA4782(w,bucket,values,err)
}
func(srv *Server) handleListObjectsV2ValuesMA4782(w http.ResponseWriter,bucket string,values url.Values,parseErr error) {
 listType,prefix,delimiter,continuationToken,encodingType,maxKeys,err:=parseListObjectsV2ValuesMA4782(values,parseErr)''')
s=s[:a]+t+s[z:]
s=one(s,'srv.handleListObjectsV2(w, bucket, rawQuery)','''if reuseListDispatchQueryMA4782{
 srv.handleListObjectsV2ValuesMA4782(w,bucket,mpQuery,qerr)
 }else{srv.handleListObjectsV2(w,bucket,rawQuery)}''')
Path(sys.argv[2]).write_text(s+"\nvar reuseListDispatchQueryMA4782 bool\n")
