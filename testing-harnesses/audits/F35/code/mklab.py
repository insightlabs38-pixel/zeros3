#!/usr/bin/env python3
# mklab.py <zeros3.go>: F35 lab instrumentation, applied in place to a disposable
# copy of the pinned engine. Mechanical: every X.Sync() -> f35Sync(X); a lab hook
# after the serve maintenance setup; PUT ingest/commit timing in handlePutObject.
import re, sys
p = sys.argv[1]
s = open(p).read()
n0 = s.count('.Sync()')
s, n = re.subn(r'\b([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\.Sync\(\)', r'f35Sync(\1)', s)
assert n == n0 == 41, (n, n0)
a = '\t\tlog.Printf("zeros3: online maintenance %s every %s", *maintMode, *maintEvery)\n\t}\n'
assert s.count(a) == 1
s = s.replace(a, a + '\tif f35LabHook != nil { // F35 lab instrumentation (research tree only)\n\t\tf35LabHook(store)\n\t}\n')
a = '\ting, err := srv.ingestRequestBody(w, r, check, true, false, nil)\n\tif err != nil {\n\t\twriteRequestError(w, err, resource)\n\t\treturn\n\t}\n\tentry, err := srv.store.commitIngested(bucket, key, ing, contentType, metadata, cond)\n'
assert s.count(a) == 1
b = ('\tf35t0 := time.Now()\n\ting, err := srv.ingestRequestBody(w, r, check, true, false, nil)\n\tif err != nil {\n\t\twriteRequestError(w, err, resource)\n\t\treturn\n\t}\n'
     '\tf35t1 := time.Now()\n\tentry, err := srv.store.commitIngested(bucket, key, ing, contentType, metadata, cond)\n'
     '\tif f35PutHook != nil {\n\t\tf35PutHook(r.ContentLength, f35t1.Sub(f35t0), time.Since(f35t1), err)\n\t}\n')
s = s.replace(a, b)
open(p, 'w').write(s)
print("ok", n)
