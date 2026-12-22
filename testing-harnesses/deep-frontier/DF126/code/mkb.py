import sys,hashlib,hmac,datetime,http.client
port,b=int(sys.argv[1]),sys.argv[2]; ak,sk='k','kkkkkkkk'
t=datetime.datetime.now(datetime.timezone.utc); ad=t.strftime('%Y%m%dT%H%M%SZ'); d=ad[:8]; h=hashlib.sha256(b'').hexdigest(); host=f'127.0.0.1:{port}'
cr=f'PUT\n/{b}\n\nhost:{host}\nx-amz-content-sha256:{h}\nx-amz-date:{ad}\n\nhost;x-amz-content-sha256;x-amz-date\n{h}'
sc=f'{d}/us-east-1/s3/aws4_request'; sts=f'AWS4-HMAC-SHA256\n{ad}\n{sc}\n{hashlib.sha256(cr.encode()).hexdigest()}'
k=('AWS4'+sk).encode()
for x in (d,'us-east-1','s3','aws4_request'): k=hmac.new(k,x.encode(),hashlib.sha256).digest()
sig=hmac.new(k,sts.encode(),hashlib.sha256).hexdigest()
c=http.client.HTTPConnection('127.0.0.1',port); c.request('PUT',f'/{b}',headers={'x-amz-content-sha256':h,'x-amz-date':ad,'Authorization':f'AWS4-HMAC-SHA256 Credential={ak}/{sc}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={sig}'})
r=c.getresponse(); print(r.status) if r.status!=200 else None
