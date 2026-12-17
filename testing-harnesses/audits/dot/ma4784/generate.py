from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,x,y):
 if a.count(x)!=1:raise ValueError(x)
 return a.replace(x,y,1)
start=s.index('func (cfg syncClientConfig) signAndDoLimit(')
end=s.index('\n// DF124:',start)
m=one(s[start:end], '''if !safe || attempt >= peerAttempts || errors.Is(err, errPeerResponseTooLarge) || !peerBackoff(ctx, attempt) {''','''if !safe || attempt >= peerAttempts || errors.Is(err, errPeerResponseTooLarge) {
            if err!=nil{return nil,nil,err}
            return resp,respBody,nil
        }
        wait,proceed:=retryWaitMA4784(ctx,resp,attempt)
        if !proceed || !wait() {''')
s=s[:start]+m+s[end:]
start=s.index('func (cfg syncClientConfig) signAndDoBody(')
end=s.index('\n// signAndDoOnce sends',start)
m=s[start:end]
m=one(m,'if err == nil {\n\t\t\tio.Copy','''backoff,proceed:=retryWaitMA4784(ctx,resp,attempt)
        if !proceed {return resp,waitAll,err}
        if err == nil {
			io.Copy''')
m=one(m,'if !peerBackoff(ctx, attempt) {','if !backoff() {')
s=s[:start]+m+s[end:]
Path(sys.argv[3]).write_text(s+"\n"+Path(sys.argv[2]).read_text())
