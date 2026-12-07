#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''func openPackMode(path string, cached bool) (*packFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &packFile{File: f, body: remoteBodyAt(path), cached: cached}, nil
}'''
b='''// Audit-only descriptor observer. Not a production policy.
var lr270LocalPackOpen func(*os.File)

func openPackMode(path string, cached bool) (*packFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	body := remoteBodyAt(path)
	if cached && body == nil && lr270LocalPackOpen != nil {
		lr270LocalPackOpen(f)
	}
	return &packFile{File: f, body: body, cached: cached}, nil
}'''
assert s.count(a)==1
p.write_text(s.replace(a,b))
