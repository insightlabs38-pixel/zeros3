import pathlib,sys
src=pathlib.Path(sys.argv[1]).read_text()
def one(a,b):
 global src
 if src.count(a)!=1: raise ValueError((a[:120],src.count(a)))
 src=src.replace(a,b)
one('roots  *rootTxn                       // Roots and the conditions on roots, staged','roots  *rootTxn                       // Roots and the conditions on roots, staged\n\tdeleteMarkers map[int]*transactionPut // explicit deletes staged outside commitMu')
one('Objects     []TransactionObject `json:"objects,omitempty"`     // those put, in order','Objects     []TransactionObject `json:"objects,omitempty"`     // those put, in order\n\tMarkers []TransactionObject `json:"delete_markers,omitempty"` // newly created explicit versioned delete markers')
one('directPut bool         // ordinary explicit PUT minted a fresh manifest','directPut bool         // ordinary explicit PUT minted a fresh manifest\n\tdirectDelete bool\n\tmarker *transactionPut')
one('case c.Delete != "":\n\t\tk, err := one(c.Delete)\n\t\tif err == nil {\n\t\t\tp.remove(k)\n\t\t}\n\t\treturn err','''case c.Delete != "":
		k, err := one(c.Delete)
		if err == nil {
			k.directDelete = true
			bucket, _, _ := strings.Cut(k.ck, "\\x00")
			if k.cur == nil && p.s.keepsVersions(bucket) && !k.gone {
				k.gone = true
				p.gone = append(p.gone, k)
			} else { p.remove(k) }
		}
		return err''')
one('puts := make([]*transactionPut, len(req.Do))\n\tfor i := range req.Do {','puts := make([]*transactionPut, len(req.Do))\n\treq.deleteMarkers = nil\n\tmarked := map[string]*transactionPut{}\n\tfor i := range req.Do {')
one('''		if c.Put == "" {
			continue
		}
		if req.DryRun {''','''		if c.Delete != "" {
			bucket, _, _ := transactionName(c.Delete, false)
			if s.keepsVersions(bucket) {
				m := marked[c.Delete]
				if m == nil {
					if req.DryRun {
						m = &transactionPut{e: &objectEntry{manifestUUID: newUUIDv7(), etag: "d41d8cd98f00b204e9800998ecf8427e", contentType: versionMarkerType}}
					} else {
						m, err = s.stagePut(&TransactionChange{ContentType: versionMarkerType})
						if err != nil { return res, err }
					}
					marked[c.Delete] = m
				}
				if req.deleteMarkers == nil { req.deleteMarkers = map[int]*transactionPut{} }
				req.deleteMarkers[i] = m
			}
		}
		if c.Put == "" {
			continue
		}
		if req.DryRun {''')
one('''		if err := p.change(i, &req.Do[i], puts[i]); err != nil {
			return err
		}
	}
	if err := p.targets''','''		if err := p.change(i, &req.Do[i], puts[i]); err != nil {
			return err
		}
		if raw := req.Do[i].Delete; raw != "" {
			b, k, _ := transactionName(raw, false)
			if x := p.keys[nsKey(b,k)]; x != nil { x.marker = req.deleteMarkers[i] }
		}
	}
	if err := p.targets''')
one('''	part int
}

func (s *Store) commitTransaction''','''	part int
	markerHist *histPending
	markerPart int
}

func (s *Store) commitTransaction''')
one('''		if versioned && (!k.directPut || k.set == nil) {
			return txnErr("bucket %s keeps versions for S3 clients: this transaction change is not supported", bucket)
		}''','''		markerDelete := versioned && k.set == nil && k.directDelete
		if versioned && !(k.directPut && k.set != nil) && !markerDelete {
			return txnErr("bucket %s keeps versions for S3 clients: this transaction change is not supported", bucket)
		}
		if markerDelete && k.marker == nil {
			return txnErr("bucket %s enabled versions while the transaction was staged; retry", bucket)
		}''')
one('''		if versioned {
			if old := k.cur; old != nil {''','''		if versioned {
			if markerDelete || k.cur != nil {
				s.mu.Lock()
				prior, err = s.histFindCK(k.ck)
				s.mu.Unlock()
				if err != nil { return err }
			}
			if old := k.cur; old != nil {''')
one('''				s.mu.Lock()
				prior, err = s.histFindCK(k.ck)
				s.mu.Unlock()
				if err != nil {
					return err
				}
				previous = archivedVersionPayload(old, reason)''','''				previous = archivedVersionPayload(old, reason)''')
one('''			set := k.set
			q := journalPutPayloadV2''','''			if markerDelete {
				if previous != nil {
					q := journalDeleteObjectPayloadV2{Bucket: bucket, Key: key, Archived: *previous}
					var payload []byte
					if req.DryRun { payload, err = json.Marshal(q) } else { payload, err = s.marshalJournalDelete(q) }
					if err == nil { part, err = w.addRaw(recordTypeDeleteObjectRootV2, payload) }
				}
			} else {
			set := k.set
			q := journalPutPayloadV2''')
one('''				part, err = w.addRaw(recordTypePutObjectRootV2, payload)
			}
		} else {''','''				part, err = w.addRaw(recordTypePutObjectRootV2, payload)
			}
			}
		} else {''')
one('''		} else {
			res.Removed++
		}
		if old := k.cur;''','''		} else if k.cur != nil {
			res.Removed++
		}
		if old := k.cur;''')
one('''		items = append(items, it)
		return nil
	}
	for _, st := range p.order''','''		if markerDelete {
			if it.hist != nil { prior = it.hist.list }
			m := k.marker.e
			payload := archivedVersionPayload(m, historyReasonDeleted)
			keepVersionID(payload, prior)
			it.markerHist, err = s.histPrepareCK(k.ck, payload, m.manifestSHA256, prior, true)
			if err != nil { return err }
		}
		items = append(items, it)
		return nil
	}
	for _, st := range p.order''')
one('''	budget := s.beginBudget()
	defer budget.abort()
	var segRecs []segRecord
	for _, x := range puts {''','''	// Separate all marker rows from predecessor rows by one part boundary.
	// Every affected key gets strictly increasing history sequence numbers;
	// different keys can still share a frame. No marker-only empty first part.
	markerPhase := false
	for i := range items {
		it := &items[i]
		if it.markerHist == nil { continue }
		if !markerPhase {
			if len(w.bodies) > 0 && len(w.bodies[len(w.bodies)-1]) > 0 {
				w.bodies, w.bases = append(w.bodies,nil), append(w.bases,w.n)
				w.last, w.set = [2]string{}, nil
			}
			markerPhase = true
		}
		b,k,_ := strings.Cut(it.key.ck,"\\x00")
		h := it.markerHist.e
		q := journalDeleteObjectPayloadV2{Bucket:b,Key:k,Archived:journalArchivedVersionPayload{VersionID:h.versionID,ManifestUUID:h.manifestUUID,ManifestSHA256:hex.EncodeToString(h.manifestSHA256[:]),Size:h.size,ETag:h.etag,ContentType:h.contentType,ArchivedAt:h.archivedAt,Reason:h.reason}}
		var data []byte
		if req.DryRun { data,err=json.Marshal(q) } else { data,err=s.marshalJournalDelete(q) }
		if err != nil { return err }
		it.markerPart,err=w.addRaw(recordTypeDeleteObjectRootV2,data)
		if err != nil { return err }
		if it.key.cur == nil { it.part = it.markerPart }
		if !req.DryRun { res.Markers=append(res.Markers,TransactionObject{Object:"s3://"+b+"/"+k,ETag:h.etag,VersionID:h.versionID,Size:0}) }
	}
	budget := s.beginBudget()
	defer budget.abort()
	var segRecs []segRecord
	for _, it := range items { if it.markerHist != nil { segRecs=append(segRecs,it.key.marker.recs...) } }
	for _, x := range puts {''')
one('''			reply.Objects = nil
			data, err = json.Marshal(reply)''','''			reply.Objects = nil
			reply.Markers = nil
			data, err = json.Marshal(reply)''')
one('''		s.objSetCK(bucket, it.key.ck, it.set, it.key.cur != nil)
		it.hist.apply(s, seq)
	}
	s.superseded''','''		if it.set != nil || it.key.cur != nil { s.objSetCK(bucket, it.key.ck, it.set, it.key.cur != nil) }
		it.hist.apply(s, seq)
		it.markerHist.apply(s,first+uint64(it.markerPart))
	}
	s.superseded''')
pathlib.Path(sys.argv[2]).write_text(src)
