"""Actual CLI subprocess, loopback only; all credentials/certs ephemeral."""
from datetime import datetime, timezone
from pathlib import Path
import hashlib, hmac, http.client, re, selectors, signal, socket, ssl, subprocess, sys, tempfile, time

loop = "127.0.0.1"
access = "MA4798LOOPBACK"
secret = "MA4798LocalFixtureSecret0123456789"
actual_line = re.compile(r"zeros3: listening on 127\.0\.0\.1:(\d+) \(")

def args(bin, store, address, tls):
    cmd = [bin, "serve", "-store", str(store), "-addr", address, "-access-key", access, "-secret-key", secret, "-region", "us-east-1"]
    if tls:
        cmd += ["-tls-cert", str(tls[0]), "-tls-key", str(tls[1])]
    return cmd

def fail(bin, name, store, address, tls, expected_marker):
    p = subprocess.run(args(bin, store, address, tls), stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=10)
    saw = bool(actual_line.search(p.stdout))
    assert p.returncode != 0 and "serve failed" in p.stdout and saw == expected_marker, (name,p.returncode,p.stdout)
    print(f"{name}: refused, readiness marker={saw}", flush=True)

def req(port, tls):
    method, region, path = "GET", "us-east-1", "/"
    host=f"{loop}:{port}"
    d=datetime.now(timezone.utc)
    stamp, day=d.strftime("%Y%m%dT%H%M%SZ"),d.strftime("%Y%m%d")
    sh=hashlib.sha256(b"").hexdigest()
    headers={"host":host,"x-amz-content-sha256":sh,"x-amz-date":stamp}
    signed=";".join(sorted(headers))
    ch="".join(f"{k}:{headers[k]}\n" for k in sorted(headers))
    can="\n".join([method,path,"",ch,signed,sh])
    scope=f"{day}/{region}/s3/aws4_request"
    msg="\n".join(["AWS4-HMAC-SHA256",stamp,scope,hashlib.sha256(can.encode()).hexdigest()])
    mac=lambda key,x: hmac.new(key,x.encode(),hashlib.sha256).digest()
    key=mac(mac(mac(mac(("AWS4"+secret).encode(),day),region),"s3"),"aws4_request")
    headers["Authorization"]=f"AWS4-HMAC-SHA256 Credential={access}/{scope}, SignedHeaders={signed}, Signature={mac(key,msg).hex()}"
    c=(http.client.HTTPSConnection(loop,port,context=ssl.create_default_context(cafile=str(tls[0])),timeout=3) if tls
       else http.client.HTTPConnection(loop,port,timeout=3))
    try:
        c.request(method,path,headers=headers)
        r=c.getresponse(); b=r.read()
        assert r.status == 200 and b"<ListAllMyBucketsResult" in b, (r.status,b)
        return b
    finally: c.close()

def positive(bin,name,store,address,tls,stock_prebind=False):
    p=subprocess.Popen(args(bin,store,address,tls),stderr=subprocess.PIPE,stdout=subprocess.DEVNULL,bufsize=0)
    lines=b""
    try:
        with selectors.DefaultSelector() as sel:
            sel.register(p.stderr,selectors.EVENT_READ)
            deadline=time.monotonic()+8
            while time.monotonic()<deadline:
                if not sel.select(max(0,deadline-time.monotonic())):break
                raw=p.stderr.read(4096)
                if not raw:break
                lines+=raw
                m=actual_line.search(lines.decode(errors="replace"))
                if m:
                    port=int(m.group(1))
                    assert port>0,(name,lines)
                    # The candidate gets no retry after the readiness line.
                    if stock_prebind:
                        while True:
                            try:
                                body=req(port,tls);break
                            except ConnectionRefusedError:
                                if p.poll() is not None or time.monotonic() >= deadline: raise
                                time.sleep(.005)
                    else:
                        body=req(port,tls)
                    p.send_signal(signal.SIGTERM)
                    status=p.wait(timeout=8)
                    assert status==0,(name,lines,p.stderr.read())
                    print(f"{name}: reachable assigned port, exact signed 200, clean SIGTERM",flush=True)
                    return body
            raise AssertionError((name,lines,p.poll()))
    finally:
        if p.poll() is None: p.kill();p.wait()

stock,candidate,disk=sys.argv[1:]
with tempfile.TemporaryDirectory(dir=disk,prefix="ready-fixtures-") as w:
    root=Path(w)
    cert,key=root/"certificate.pem",root/"key.pem"
    o=subprocess.run(["openssl","req","-x509","-newkey","ec","-pkeyopt","ec_paramgen_curve:prime256v1","-nodes",
        "-days","1","-subj","/CN=127.0.0.1","-addext","subjectAltName=IP:127.0.0.1","-keyout",str(key),"-out",str(cert)],
        capture_output=True,text=True,timeout=10)
    assert o.returncode==0,o.stderr
    with socket.socket() as occupied:
        occupied.bind((loop,0)); occupied.listen()
        address=f"{loop}:{occupied.getsockname()[1]}"
        fail(stock,"stock occupied bind",root/"oldbind",address,None,True)
        fail(candidate,"candidate occupied bind",root/"newbind",address,None,False)
    invalid=(root/"missing-cert",root/"missing-key")
    fail(stock,"stock invalid TLS",root/"oldtls",f"{loop}:0",invalid,True)
    fail(candidate,"candidate invalid TLS",root/"newtls",f"{loop}:0",invalid,False)
    with socket.socket() as probe:
        probe.bind((loop,0))
        stock_addr=f"{loop}:{probe.getsockname()[1]}"
    stock_body=positive(stock,"stock HTTP body control",root/"stock-plain",stock_addr,None,True)
    plain=positive(candidate,"candidate HTTP",root/"plain",f"{loop}:0",None)
    secure=positive(candidate,"candidate TLS",root/"secure",f"{loop}:0",(cert,key))
    assert stock_body==plain==secure, (stock_body,plain,secure)
