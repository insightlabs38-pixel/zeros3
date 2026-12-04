from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
flags=sys.argv[3].split(',')
def f(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:100])
 s=s.replace(a,b)
def within(start,end,a,b):
 global s
 i=s.index(start);j=s.index(end,i)
 p=s[i:j]
 assert p.count(a)==1,(p.count(a),a[:120])
 s=s[:i]+p.replace(a,b)+s[j:]
if 'hint' in flags or 'hintmul' in flags:
 f('func projectionHintPositions(a, b []byte, width, leaf int) []projectionPosition {', '''func projectionHintPositions(a, b []byte, width, leaf int) []projectionPosition {
	// For a small pair of leaf buckets, consume exact matches with a
	// local mask. The wider case retains amortized map lookup.
	if len(a)/width <= 8 && len(b)/width <= 8 {
		var consumed uint16
		var out []projectionPosition
		for at := 0; at < len(a); at += width {
			needle := a[at : at+width]
			matched := false
			for p := 0; p < len(b); p += width {
				bit := uint16(1) << (p / width)
				if consumed&bit == 0 && bytes.Equal(needle, b[p:p+width]) {
					consumed |= bit
					matched = true
					break
				}
			}
			if !matched {
				out = append(out, projectionPosition{leaf, at / width})
			}
		}
		return out
	}
''')
if 'hintmul' in flags:
 f('if len(a)/width <= 8 && len(b)/width <= 8 {','if len(a) <= 8*width && len(b) <= 8*width {')
if 'guardjoin' in flags:
 f('''	edits := make(map[string]projectionEdit, len(a)+len(b))
	old := make(map[string]projectionEdit, len(a))
	for _, row := range a {
		old[row.key] = row
		edits[row.key] = projectionEdit{key: row.key, remove: true}
	}''','''	// A left-only item already has a slot in edits. Hold the local
	// root guard there until the peer approves the deletion.
	edits := make(map[string]projectionEdit, len(a)+len(b))
	for _, row := range a {
		edits[row.key] = projectionEdit{key: row.key, remove: true, guard: row.sum}
	}''')
 f('''		p.edits, p.status = append(p.edits, edit), append(p.status, code)
		if mirror && edit.remove {
			p.guards = append(p.guards, old[edit.key])
		}''','''		if mirror && edit.remove {
			p.guards = append(p.guards, projectionEdit{key: edit.key, sum: edit.guard})
			edit.guard = [32]byte{}
		}
		p.edits, p.status = append(p.edits, edit), append(p.status, code)''')
if 'sortjoin' in flags:
 a='''	edits := make(map[string]projectionEdit, len(a)+len(b))
	old := make(map[string]projectionEdit, len(a))
	for _, row := range a {
		old[row.key] = row
		edits[row.key] = projectionEdit{key: row.key, remove: true}
	}
	for _, row := range b {
		edits[row.key] = row
	}
	selected := make([]projectionEdit, 0, len(edits))
	for _, key := range slices.Sorted(maps.Keys(edits)) {
		selected = append(selected, edits[key])
	}'''
 b='''	sortRows := func(in []projectionEdit) []projectionEdit {
		slices.SortStableFunc(in, func(a, b projectionEdit) int { return cmp.Compare(a.key,b.key) })
		out := in[:0]
		for i, row := range in {
			if i+1==len(in) || in[i+1].key!=row.key {
				out=append(out,row)
			}
		}
		return out
	}
	a,b=sortRows(a),sortRows(b)
	selected:=make([]projectionEdit,0,len(a)+len(b))
	for i,j:=0,0; i<len(a)||j<len(b); {
		if j==len(b) || i<len(a)&&a[i].key<b[j].key {
			row:=a[i]
			selected=append(selected,projectionEdit{key:row.key,remove:true,guard:row.sum})
			i++
		} else {
			if i<len(a)&&a[i].key==b[j].key {i++}
			selected=append(selected,b[j])
			j++
		}
	}'''
 f(a,b)
 f('''		p.edits, p.status = append(p.edits, edit), append(p.status, code)
		if mirror && edit.remove {
			p.guards = append(p.guards, old[edit.key])
		}''','''		if mirror && edit.remove {
			p.guards = append(p.guards, projectionEdit{key: edit.key, sum: edit.guard})
			edit.guard = [32]byte{}
		}
		p.edits, p.status = append(p.edits, edit), append(p.status, code)''')
if 'control' in flags:
 f('''	body, err := json.Marshal(nativeBatchEnvelope[T]{Version: nativeBatchVersion, Items: items})
	if err != nil {
		return output, err
	}
	if len(body) > maxNativeBatchBytes {''','''	body, err := json.Marshal(nativeBatchEnvelope[T]{Version: nativeBatchVersion, Items: items})
	if err != nil {
		return output, err
	}
	return nativeBatchCallEncoded[R](cfg,path,body)
}

func nativeBatchCallEncoded[R any](cfg syncClientConfig,path string,body []byte) (R,error) {
	var output R
	if len(body) > maxNativeBatchBytes {''')
 f('''	reply, err := nativeBatchCall[T, nativeBatchEnvelope[nativeBatchItem]](cfg, path, items)
	if err != nil {
		return nil, err
	}
	if reply.Version != nativeBatchVersion || len(reply.Items) != len(items) {''','''	reply, err := nativeBatchCall[T, nativeBatchEnvelope[nativeBatchItem]](cfg, path, items)
	return nativeBatchCheckedItems(reply,len(items),err)
}

func nativeBatchCheckedItems(reply nativeBatchEnvelope[nativeBatchItem], count int, err error) ([]nativeBatchItem,error) {
	if err != nil {
		return nil, err
	}
	if reply.Version != nativeBatchVersion || len(reply.Items) != count {''')
 within('func replicateNativeWindow(', 'func printNsReplicateSummary(',
   'replies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, commits)',
   'reply, err := nativeBatchCallEncoded[nativeBatchEnvelope[nativeBatchItem]](cfg.Dest, nativeBatchCommit, control)\n\t\treplies, err := nativeBatchCheckedItems(reply,len(commits),err)')
if 'credit' in flags:
 m='func replicateNativeWindow('
 e='func printNsReplicateSummary('
 within(m,e,'missing := make(map[string]bool)','missing := make(map[string]uint8)')
 within(m,e,'missing[chunk.SHA256] = true','missing[chunk.SHA256] = 1')
 within(m,e,'\t\tcredited := make(map[string]bool)\n','')
 within(m,e,'''				if missing[chunk.SHA256] {
					result.Stats.MissingChunkOccur++
					if !credited[chunk.SHA256] {
						credited[chunk.SHA256] = true''','''				if state := missing[chunk.SHA256]; state != 0 {
					result.Stats.MissingChunkOccur++
					if state == 1 {
						missing[chunk.SHA256] = 2''')
if 'length' in flags:
 f('return data + int64(len(strconv.FormatInt(data, 16))+len(awsChunkSigMarker)+2*sha256.Size+4)','''digits := 1
	if data >= 0 {
		digits = max(1,(bits.Len64(uint64(data))+3)/4)
	} else {
		digits = len(strconv.FormatInt(data, 16))
	}
	return data + int64(digits+len(awsChunkSigMarker)+2*sha256.Size+4)''')

if 'arena' in flags:
 start,end='func relayNativeStreams(','func nativeObjectDescription('
 within(start,end,'payloads := make([][]byte, len(records))','''payloads := make([][]byte, len(records))
				// Small payloads can share pages local to this one producer.
				// The callback owns its input only during emit: always copy
				// native input into owned bytes, never keep producer aliases.
				var page []byte
				const wirePage = 16 << 10''')
 within(start,end,'payloads[i] = bytes.Clone(wire)','''if len(wire) > wirePage/4 {
						payloads[i] = bytes.Clone(wire)
					} else {
						if len(wire) > cap(page)-len(page) {
							page = make([]byte,0,wirePage)
						}
						at := len(page)
						page = append(page,wire...)
						payloads[i] = page[at:len(page):len(page)]
					}''')

if 'snapshot' in flags or 'snapgrow' in flags or 'snapdirect' in flags:
 f('''	payload, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	if len(payload) > maxSnapshotPayload {
		return nil, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", len(payload), maxSnapshotPayload)
	}
	frame := make([]byte, snapshotHeaderSize, snapshotHeaderSize+len(payload)+4)
	copy(frame[0:4], snapshotMagic)
	binary.BigEndian.PutUint16(frame[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(frame[6:10], uint32(len(payload)))
	frame = append(frame, payload...)
	crc := crc32.Checksum(frame, castagnoliTable)
	crcBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(crcBytes, crc)
	return append(frame, crcBytes...), nil''','''	var output bytes.Buffer
	RESERVE
	output.Write(make([]byte,snapshotHeaderSize))
	if err := json.NewEncoder(&output).Encode(d); err != nil {
		return nil, err
	}
	// Encoder appends one newline, not part of the existing frame.
	frame := output.Bytes()[:output.Len()-1]
	payload := len(frame)-snapshotHeaderSize
	if payload > maxSnapshotPayload {
		return nil, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", payload, maxSnapshotPayload)
	}
	copy(frame[0:4], snapshotMagic)
	binary.BigEndian.PutUint16(frame[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(frame[6:10], uint32(payload))
	return binary.BigEndian.AppendUint32(frame, crc32.Checksum(frame, castagnoliTable)), nil'''.replace('\tRESERVE','\toutput.Grow(min(len(d.Entries),maxSnapshotEntries)*184+4096)' if 'snapgrow' in flags else ''))

if 'snapdirect' in flags:
 f('''func encodeSnapshotDescriptor(d snapshotDescriptorV1) ([]byte, error) {
	var output bytes.Buffer

	output.Write(make([]byte,snapshotHeaderSize))
	if err := json.NewEncoder(&output).Encode(d); err != nil {
		return nil, err
	}
	// Encoder appends one newline, not part of the existing frame.
	frame := output.Bytes()[:output.Len()-1]''','''// snapshotFrameSink keeps four available bytes for the trailing CRC.
type snapshotFrameSink struct { frame []byte }
func (s *snapshotFrameSink) Write(p []byte) (int,error) {
	s.frame=slices.Grow(s.frame,len(p)+4)
	s.frame=append(s.frame,p...)
	return len(p),nil
}

func encodeSnapshotDescriptor(d snapshotDescriptorV1) ([]byte, error) {
	sink:=snapshotFrameSink{frame:make([]byte,snapshotHeaderSize)}
	if err := json.NewEncoder(&sink).Encode(d); err != nil {
		return nil, err
	}
	// Encoder appends one newline, not part of the existing frame.
	frame := sink.frame[:len(sink.frame)-1]''')

Path(sys.argv[2]).write_text(s)
