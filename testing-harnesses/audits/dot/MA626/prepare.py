import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='07e7a247a3877363ee9db59ba4faed89aa755b6ea6923d0809352082a123a5da'
s=s.decode()
def ch(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
ch('index620 [numScopes]*tierScopeIndex620','index620 *[numScopes]*tierScopeIndex620')
ch('''		if len(rules) > 32 {
			rs.index620[sc]''','''		if len(rules) > 32 {
			if rs.index620 == nil {
				rs.index620 = new([numScopes]*tierScopeIndex620)
			}
			rs.index620[sc]''')
ch('''func (rs tierResolver) resolve(scope rootScope, bucket, key string) tier {
	if x := rs.index620[scope]; x != nil {
		return x.resolve(bucket, key)
	}''','''func (rs *tierResolver) resolve(scope rootScope, bucket, key string) tier {
	if rs.index620 != nil {
		if x := rs.index620[scope]; x != nil {
			return x.resolve(bucket, key)
		}
	}''')
pathlib.Path(sys.argv[2]).write_text(s)
