from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("TestMA2589AuthorityMultipleLeaderCohorts","TestMA2592AuthoritySharedDiscovery").replace("newMA2589Cohort","newMA2592Cohort").replace("ma2589Cohort","ma2592Cohort").replace("MA2589 rep=","MA2592 rep=")
tag="\t\t\tvar errs [n]error"
assert tag in s
s=s.replace(tag,'''			session := newSyncSession()
			for _,src := range sources {
				_,e:=session.discover(syncClientConfig{Endpoint:src.URL,Bucket:"b",Creds:creds,Region:defaultRegion,HTTPClient:src.Client()})
				mustOK(t,e)
			}
			_,e:=session.discover(syncClientConfig{Endpoint:dest.URL,Bucket:"b",Creds:creds,Region:defaultRegion,HTTPClient:dest.Client()})
			mustOK(t,e)
'''+tag)
tag="PreferAuthority: true,"
assert s.count(tag)==1
s=s.replace(tag,"PreferAuthority: true, session:session,")
Path(sys.argv[2]).write_text(s)
