#!/usr/bin/env python3
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
a=s.index("func TestMA3147SignedBundleTransport(")
b=s.index("\n\tvar sparse",a)
fixture=s[a:b].replace("TestMA3147SignedBundleTransport(","TestMA3165GroupedTiming(")
anchor='backend := newDF22Remote(t)'
assert fixture.count(anchor)==1
fixture=fixture.replace(anchor,'''backend := newDF22Remote(t)
	var delay atomic.Int64
	server:=NewServer(backend.store,Credentials{
		AccessKeyID:os.Getenv("ZEROS3_REMOTE_ACCESS_KEY_ID"),
		SecretAccessKey:os.Getenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY"),
	},"us-east-1")
	wrapper:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if ms:=delay.Load();r.Method==http.MethodGet&&ms>0 {
			timer:=time.NewTimer(time.Duration(ms)*time.Millisecond)
			select {
			case <-timer.C:
			case <-r.Context().Done():
				timer.Stop()
				return
			}
		}
		server.ServeHTTP(w,r)
	}))
	defer wrapper.Close()
	backend.url=wrapper.URL''')
s=Path(sys.argv[2]).read_text()
assert s.count("/* REAL FIXTURE */")==1
Path(sys.argv[3]).write_text(s.replace("/* REAL FIXTURE */",fixture+"\n"))
