import http.server, hashlib, base64, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_any(self):
        n = int(self.headers.get("Content-Length") or 0); b = self.rfile.read(n) if n else b""
        print(self.command, self.path, dict(self.headers), "bodyhex", hashlib.sha256(b).hexdigest(), "b64", base64.b64encode(hashlib.sha256(b).digest()).decode(), flush=True)
        body = b'{"defaults":{},"overrides":{}}' if "config" in self.path else b'{}'
        code = 200 if "config" in self.path else (404 if self.command=="GET" else 500)
        if code==404: body=b'{"error":{"message":"no","type":"NoSuchTableException","code":404}}'
        self.send_response(code); self.send_header("Content-Type","application/json"); self.send_header("Content-Length",str(len(body))); self.end_headers(); self.wfile.write(body)
    do_GET = do_POST = do_HEAD = do_any
http.server.HTTPServer(("127.0.0.1", 9431), H).serve_forever()
