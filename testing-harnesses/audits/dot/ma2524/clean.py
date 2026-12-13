from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (srv *Server) writeNativeBatchDescribe(')
b=s.index('func decodeNativeBatch[',a)
x=s[a:b]
def replace(a,b):
 global x
 assert x.count(a)==1
 x=x.replace(a,b)
replace('rows []nativeBatchObject, typed bool)', 'rows []nativeBatchObject)')
replace('canonical := typed','canonical := true')
replace('''		if typed {
			var captured nativeDescribeWriter
			srv.handleSyncDescribeObject(&captured, req)
			canonical = canonical && captured.canonical
			reply.Items[i] = captured.item
		} else {
			var captured nativeBatchWriter
			srv.handleSyncDescribeObject(&captured, req)
			reply.Items[i] = captured.item
		}''','''		var captured nativeDescribeWriter
		srv.handleSyncDescribeObject(&captured, req)
		canonical = canonical && captured.canonical
		reply.Items[i] = captured.item''')
s=s[:a]+x+s[b:]
old='srv.writeNativeBatchDescribe(w, r, items, true)'
assert s.count(old)==1
q.write_text(s.replace(old,'srv.writeNativeBatchDescribe(w, r, items)'))
