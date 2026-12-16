from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func nativeBatchCall[');j=s.index('func wireAWSChunkSize(',i);f=s[i:j]
x='''	if len(body) > maxNativeBatchBytes {
		return output, errNativeBatchSize
	}
	resp, reply, err := cfg.signAndDoLimit'''
assert f.count(x)==1
f=f.replace(x,'''	return ma4350BatchBody[R](cfg,path,body)
}

func ma4350BatchBody[R any](cfg syncClientConfig,path string,body []byte)(R,error){
	var output R
	if len(body) > maxNativeBatchBytes {
		return output, errNativeBatchSize
	}
	resp, reply, err := cfg.signAndDoLimit''')
s=s[:i]+f+s[j:]
i=s.index('type nativeReplWindow struct');j=s.index('func planNativeReplWindow(',i);f=s[i:j]
x='\tcommits      []syncCommitRequest'
assert f.count(x)==1
f=f.replace(x,x+'\n\tma4350Body []byte')
s=s[:i]+f+s[j:]
i=s.index('func planNativeReplWindow(');j=s.index('// runNativeReplWindow',i);f=s[i:j]
x='''	control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	if err != nil {
		return err
	}
	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}'''
assert f.count(x)==1
f=f.replace(x,'''	if err:=ma4350PriceControl(w);err!=nil{return err}''')
s=s[:i]+f+s[j:]
i=s.index('func runNativeReplWindow(');j=s.index('// printNsReplicateSummary',i);f=s[i:j]
x='\t\treplies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)'
assert f.count(x)==1
f=f.replace(x,'''		var replies []nativeBatchItem
		var err error
		if w.ma4350Body!=nil {
			var reply nativeBatchEnvelope[nativeBatchItem]
			reply,err=ma4350BatchBody[nativeBatchEnvelope[nativeBatchItem]](cfg.Dest,nativeBatchCommit,w.ma4350Body)
			if err==nil&&(reply.Version!=nativeBatchVersion||len(reply.Items)!=len(w.commits)){
				err=errors.New("native batch reply does not match its request")
			}
			replies=reply.Items
			w.ma4350Body=nil
		}else{
			replies,err=nativeBatchItems(cfg.Dest,nativeBatchCommit,w.commits)
		}''')
s=s[:i]+f+s[j:]
s+='''
type ma4350Count int
func(c *ma4350Count) Write(p []byte)(int,error){*c+=ma4350Count(len(p));return len(p),nil}

func ma4350PriceControl(w *nativeReplWindow)error{
	e:=nativeBatchEnvelope[syncCommitRequest]{Version:nativeBatchVersion,Items:w.commits}
	mode:=ma4350Mode.Load()
	if mode==1{
		var c ma4350Count
		if err:=json.NewEncoder(&c).Encode(e);err!=nil{return err}
		if int(c)-1>maxNativeBatchBytes{return errNativeBatchSize}
		return nil
	}
	body,err:=json.Marshal(e)
	if err!=nil{return err}
	if len(body)>maxNativeBatchBytes{return errNativeBatchSize}
	if mode==2 && len(body)<=64<<10 && len(w.commits)>0{w.ma4350Body=body}
	return nil
}
'''
q.write_text(s)
