from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k="func (r *remoteStore) do(ctx context.Context, op, method, rawURL string, body []byte, hdr map[string]string, handle func(*http.Response) error) error {"
assert s.count(k)==1
s=s.replace(k,k+'''
    return r.ma3265Do(ctx,op,method,rawURL,body,hdr,remoteAttempts,handle)
}

func (r *remoteStore) ma3265Do(ctx context.Context, op, method, rawURL string, body []byte, hdr map[string]string, attempts int, handle func(*http.Response) error) error {''')
k="for attempt := range remoteAttempts {"
assert s.count(k)==1
s=s.replace(k,"for attempt := range attempts {")
k="func (r *remoteStore) getInto(ctx context.Context, key string, size, off int64, dst [][]byte, filled func(i int)) error {"
assert s.count(k)==1
s=s.replace(k,k+'''
    return r.ma3265GetInto(ctx,key,size,off,dst,filled,remoteAttempts)
}

func (r *remoteStore) ma3265GetInto(ctx context.Context, key string, size, off int64, dst [][]byte, filled func(i int), attempts int) error {''')
k='err := r.do(ctx, "get "+key, http.MethodGet, r.objectURL(key, ""), nil, hdr, func(resp *http.Response) error {'
assert s.count(k)==1
s=s.replace(k,k.replace('r.do(','r.ma3265Do(').replace('nil, hdr, func','nil, hdr, attempts, func'))
k="go func() { got <- r.getInto(ctx, key, size, at, [][]byte{buf}, nil) }()"
assert s.count(k)==1
s=s.replace(k,'''attempts:=remoteAttempts
    if ma3265SingleAttempt.Load(){attempts=1}
    go func() { got <- r.ma3265GetInto(ctx,key,size,at,[][]byte{buf},nil,attempts) }()''')
b.write_text(s+"\nvar ma3265SingleAttempt atomic.Bool\n")
