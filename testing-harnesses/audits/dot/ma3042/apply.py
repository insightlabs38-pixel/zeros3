#!/usr/bin/env python3
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:80])
 s=s.replace(a,b)
edit('''	defer f.Close()
	// io.ReadAll's loop, with the buffer sized from the file once''','''	defer f.Close()
	fi, _ := f.Stat()
	return readBoundedOpenFile(f, fi, limit)
}

func readBoundedOpenFile(f *os.File, fi os.FileInfo, limit int64) ([]byte, error) {
	// io.ReadAll's loop, with the buffer sized from the file once''')
edit('if fi, err := f.Stat(); err == nil && fi.Size() > 0 {','if fi != nil && fi.Size() > 0 {')
edit('''func (s *Store) readSnapshotFrameStat(id string)''','''var ma3042SameHandle bool

func ma3042ReadFrame(path string, limit int64) ([]byte, os.FileInfo, error) {
 f,err:=os.Open(path)
 if err!=nil{return nil,nil,err}
 defer f.Close()
 fi,err:=f.Stat()
 if err!=nil{return nil,nil,err}
 b,err:=readBoundedOpenFile(f,fi,limit)
 return b,fi,err
}

func (s *Store) readSnapshotFrameStat(id string)''')
edit('''	fi, err := os.Stat(path)
	var data []byte
	if err == nil {
		data, err = readBoundedFile(path, maxSnapshotPayload+snapshotHeaderSize+4)
	}''','''	var fi os.FileInfo
	var data []byte
	var err error
	const limit=maxSnapshotPayload+snapshotHeaderSize+4
	if ma3042SameHandle {
		data,fi,err=ma3042ReadFrame(path,limit)
	} else {
		fi,err=os.Stat(path)
		if err==nil {data,err=readBoundedFile(path,limit)}
	}''')
dst.write_text(s)
