from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
if sys.argv[3] == "candidate":
    s=edit(s,'''		if remoteBodyCount.Load() > 0 {
			if rs, err := remoteStoreFor(s.root); err == nil {
				rs.fills.settle()
			}
		}''','''		if rs := remoteStoreIfOpen(s.root); rs != nil {
			rs.fills.settle()
		}''')
    s=edit(s,'if rs, err := remoteStoreFor(s.root); err == nil {\n\t\tf.ahead = rs.aheadBytes()',
             'if rs := remoteStoreIfOpen(s.root); rs != nil {\n\t\tf.ahead = rs.aheadBytes()')
    s=edit(s,'if rs, err := remoteStoreFor(m.s.root); err == nil {\n\t\tahead = rs.aheadBytes()',
             'if rs := remoteStoreIfOpen(m.s.root); rs != nil {\n\t\tahead = rs.aheadBytes()')
    s=edit(s,'// remoteStoreFor returns the store root', '''// remoteStoreIfOpen lets planning read link estimates without opening a
// client. A newly created client would have no samples and use the default
// window. An existing fill always belongs to a published remote client.
func remoteStoreIfOpen(root string) *remoteStore {
	if v, ok := remoteStores.Load(filepath.Clean(root)); ok {
		return v.(*remoteStore)
	}
	return nil
}

// remoteStoreFor returns the store root''')
if len(sys.argv)==5 and sys.argv[4]=="observe":
    s=edit(s,'func readRemoteConfig(root string) (remoteConfig, error) {','func readRemoteConfig(root string) (remoteConfig, error) {\n\tma2665ObserveReadRemoteConfig(root)')
Path(sys.argv[2]).write_text(s)
