import sys,hashlib,hmac,datetime,urllib.request
ak,sk='AKIATESTCLI0000001','TestSecretCLI0123456789'
def req(method,path,body=b''):
    t=datetime.datetime.utcnow(); amz=t.strftime('%Y%m%dT%H%M%SZ'); d=t.strftime('%Y%m%d')
    ph=hashlib.sha256(body).hexdigest(); host='127.0.0.1:9224'
    p,_,q=path.partition('?')
    canon='\n'.join([method,p,q,'host:'+host,'x-amz-content-sha256:'+ph,'x-amz-date:'+amz,'','host;x-amz-content-sha256;x-amz-date',ph])
    scope=d+'/us-east-1/s3/aws4_request'
    sts='\n'.join(['AWS4-HMAC-SHA256',amz,scope,hashlib.sha256(canon.encode()).hexdigest()])
    k=('AWS4'+sk).encode()
    for x in (d,'us-east-1','s3','aws4_request'): k=hmac.new(k,x.encode(),hashlib.sha256).digest()
    sig=hmac.new(k,sts.encode(),hashlib.sha256).hexdigest()
    r=urllib.request.Request('http://'+host+path,data=body if method in('PUT','POST') else None,method=method,headers={'x-amz-date':amz,'x-amz-content-sha256':ph,
      'Authorization':'AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=%s'%(ak,scope,sig)})
    try: return urllib.request.urlopen(r).status
    except urllib.error.HTTPError as e: return e.code
for a in sys.argv[1:]:
    m,path,*b=a.split(' ',2)
    print(m,path,req(m,path,(b[0] if b else '').encode()))
