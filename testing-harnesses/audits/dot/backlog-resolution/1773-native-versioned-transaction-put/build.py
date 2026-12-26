from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	added bool         // its row is made'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    directPut bool // ordinary explicit PUT minted a fresh manifest
''',1)
needle='''		return p.write(bucket, key, put.e, nil)
	case c.Delete != "":'''
assert s.count(needle)==1
s=s.replace(needle,'''		if err:=p.write(bucket,key,put.e,nil);err!=nil{return err}
        p.keys[nsKey(bucket,key)].directPut=true
        return nil
	case c.Delete != "":''',1)
needle='// frames()' # not used
a=s.index('func (w *transactionWriter) frames()')
s=s[:a]+'''// addRaw records the ordinary explicit payload unchanged inside the
// existing transaction framing. It is used when visible version identity
// cannot be represented by the compact transaction-derived history ID.
func (w *transactionWriter) addRaw(typ byte,data []byte)(int,error){
 if typ!=recordTypePutObjectRootV2&&typ!=recordTypeDeleteObjectRootV2{return 0,txnErr("unsupported raw transaction row")}
 w.room()
 part:=len(w.bodies)-1
 b:=w.bodies[part];from:=len(b)
 b=append(binary.AppendUvarint(append(b,transactionRowRaw,typ),uint64(len(data))),data...)
 w.bodies[part]=b;w.set=nil;w.n++
 if w.bytes+=len(b)-from;w.bytes>transactionMaxFrames{return 0,fmt.Errorf("%w: its record would pass %d bytes",errTransaction,transactionMaxFrames)}
 return part,nil
}

'''+s[a:]
a=s.index('func (s *Store) commitTransaction(');b=s.index('// planTransaction',a)
t=s[a:b]
needle='''		if s.keepsVersions(bucket) { // its rows cannot hold version IDs, nor deletes their markers
			return txnErr("bucket %s keeps versions for S3 clients: change its objects one by one", bucket)
		}'''
assert needle in t
t=t.replace(needle,'''		versioned:=s.keepsVersions(bucket)
        if versioned&&(!k.directPut||k.set==nil){
            return txnErr("bucket %s keeps versions for S3 clients: this transaction change is not supported",bucket)
        }''',1)
needle='''		part, err := w.add(k.ck, k.set, k.cur, reason)
		if err != nil {
			return err
		}'''
assert needle in t
t=t.replace(needle,'''		var part int
        var err error
        var previous *journalArchivedVersionPayload
        var prior []*historyVersionEntry
        if versioned{
          if old:=k.cur;old!=nil{
            s.mu.Lock();prior,err=s.histFindCK(k.ck);s.mu.Unlock()
            if err!=nil{return err}
            previous=archivedVersionPayload(old,reason)
            keepVersionID(previous,prior)
          }
          set:=k.set
          q:=journalPutPayloadV2{Bucket:bucket,Key:key,ManifestUUID:set.manifestUUID,ManifestSHA256:hex.EncodeToString(set.manifestSHA256[:]),Size:set.size,ETag:set.etag,ContentType:set.contentType,VersionID:set.manifestUUID,Previous:previous}
          var payload []byte
          if req.DryRun{payload,err=json.Marshal(q)}else{payload,err=s.marshalJournalPut(q,set.manifestSHA256)}
          if err==nil{part,err=w.addRaw(recordTypePutObjectRootV2,payload)}
        }else{part,err=w.add(k.ck,k.set,k.cur,reason)}
        if err!=nil{return err}''',1)
needle='''		if old := k.cur; old != nil {
			s.mu.Lock()
			prior, err := s.histFindCK(k.ck)
			s.mu.Unlock()
			if err != nil {
				return err
			}
			v := transactionVersion(w.head.txn, i)
			e := &historyVersionEntry{versionID: string(nsAppendUUID(nil, v[:])), manifestUUID: old.manifestUUID, manifestSHA256: old.manifestSHA256,
				size: old.size, etag: old.etag, contentType: old.contentType, archivedAt: now, reason: reason}
			it.hist = &histPending{ck: k.ck, e: e, list: append(prior, e)}
		}'''
assert needle in t
t=t.replace(needle,'''		if old:=k.cur;old!=nil{
          if versioned{
            it.hist,err=s.histPrepareCK(k.ck,previous,old.manifestSHA256,prior,true)
            if err!=nil{return err}
          }else{
            s.mu.Lock();prior,err:=s.histFindCK(k.ck);s.mu.Unlock()
            if err!=nil{return err}
            v:=transactionVersion(w.head.txn,i)
            e:=&historyVersionEntry{versionID:string(nsAppendUUID(nil,v[:])),manifestUUID:old.manifestUUID,manifestSHA256:old.manifestSHA256,size:old.size,etag:old.etag,contentType:old.contentType,archivedAt:now,reason:reason}
            it.hist=&histPending{ck:k.ck,e:e,list:append(prior,e)}
          }
        }''',1)
s=s[:a]+t+s[b:]
Path('/tmp/zs-resume/studies/1773/modified.go.txt').write_text(s)
