import hmac, hashlib, re, ast, urllib.parse
line=open("req.txt").read()
m=re.match(r"(\w+) (\S+) (\{.*\}) bodyhex", line); method,path,h=m.group(1),m.group(2),ast.literal_eval(m.group(3))
auth=h["Authorization"]; sh=re.search("SignedHeaders=([^,]+)",auth).group(1).split(";"); sig=re.search("Signature=(\w+)",auth).group(1)
K="zeros3exampleSecretKeyForM1TestingOnly01"; date=h["X-Amz-Date"]
hl={k.lower():v for k,v in h.items()}
def S(k,m): return hmac.new(k,m.encode(),hashlib.sha256).digest()
key=S(S(S(S(("AWS4"+K).encode(),date[:8]),"us-east-1"),"s3"),"aws4_request")
p,q=(path.split("?",1)+[""])[:2]
for name,uri in [("asis",p),("double",urllib.parse.quote(p,safe="/~")),("decoded",urllib.parse.unquote(p)),("lower",p.replace("%1F","%1f"))]:
    cr="\n".join([method,uri,q,"".join(f"{x}:{hl[x].strip()}\n" for x in sh),";".join(sh),hl["x-amz-content-sha256"]])
    sts="\n".join(["AWS4-HMAC-SHA256",date,f"{date[:8]}/us-east-1/s3/aws4_request",hashlib.sha256(cr.encode()).hexdigest()])
    print(name, uri, hmac.new(key,sts.encode(),hashlib.sha256).hexdigest()==sig)
