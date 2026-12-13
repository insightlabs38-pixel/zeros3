from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
s=edit(s,'type syncObjectDescriptor struct {','type syncObjectDescriptor struct {\n\tNativeChunkCount *int `json:"native_chunk_count,omitempty"`')
s=edit(s,'NativeIdentityBatch bool   `json:"native_identity_batch,omitempty"`','NativeIdentityBatch bool   `json:"native_identity_batch,omitempty"`\n\tNativeIdentityCounts bool `json:"native_identity_counts,omitempty"`')
s=edit(s,'d.NativeIdentityBatch = true','d.NativeIdentityBatch = true\n\td.NativeIdentityCounts = true')
a=s.index('func (srv *Server) handleSyncDescribeObject')
b=s.index('// rootRef identifies',a)
method=edit(s[a:b],'\twriteSyncJSON(w, http.StatusOK, syncObjectDescriptor{','''	var nativeCount *int
	if projectBatch {
		n := len(man.Chunks)
		nativeCount = &n
	}
	writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{
		NativeChunkCount: nativeCount,''')
s=s[:a]+method+s[b:]
s=edit(s,'type namespaceReplicateConfig struct {','type namespaceReplicateConfig struct {\n\tPreferSourceIdentity bool // experimental: optimize mostly unchanged reruns only')
assert s.count('planNativeReplWindow(cfg, dst, w)')==2
s=s.replace('planNativeReplWindow(cfg, dst, w)','planNativeReplWindow(cfg, src, dst, w)')
s=edit(s,'func planNativeReplWindow(cfg namespaceReplicateConfig, dst syncDiscoveryResponse, w *nativeReplWindow) error {','''// nativeSourceIdentityWidth maps the first changed row that did not fit
// back to its original position, including intervening unchanged rows.
func nativeSourceIdentityWidth(err error, positions []int, window int) error {
	var h *nativeDescribeBatchSizeError
	if errors.As(err, &h) && h.prefix > 0 && h.prefix < len(positions) {
		if n := positions[h.prefix]; n > 0 && n < window {
			return &nativeDescribeBatchSizeError{n}
		}
	}
	return errNativeBatchSize
}

func sameProjectedNativeSource(projected, full syncObjectDescriptor) bool {
	if projected.VersionID == "" || projected.PublicationSequence == 0 ||
		projected.VersionID != full.VersionID || projected.PublicationSequence != full.PublicationSequence ||
		projected.NativeChunkCount == nil || *projected.NativeChunkCount != len(full.Chunks) {
		return false
	}
	same, _ := descriptorIdentity(projected).match(descriptorIdentity(full))
	return same
}

func planNativeReplWindow(cfg namespaceReplicateConfig, src, dst syncDiscoveryResponse, w *nativeReplWindow) error {''')
a=s.index('func planNativeReplWindow(')
b=s.index('// runNativeReplWindow',a)
m=s[a:b]
m=edit(m,'\tvar to []nativeBatchItem','''	sourceView := source
	if cfg.PreferSourceIdentity && cfg.IfUnchanged && src.NativeIdentityBatch && src.NativeIdentityCounts {
		sourceView = slices.Clone(source)
		for i := range sourceView {
			sourceView[i].IdentityOnly = true
		}
	}
	var to []nativeBatchItem''')
m=edit(m,'from, err := nativeBatchItems(cfg.Source, nativeBatchDescribe, source)','from, err := nativeBatchItems(cfg.Source, nativeBatchDescribe, sourceView)')
m=edit(m,'\tvar unique []syncChunkDescriptor','''	var projected []syncObjectDescriptor
	var projectionErrs []error
	if len(sourceView) > 0 && sourceView[0].IdentityOnly {
		projected = make([]syncObjectDescriptor, len(source))
		projectionErrs = make([]error, len(source))
		var positions []int
		var fullView []nativeBatchObject
		for i, item := range from {
			p, err := nativeObjectDescription(item, sourceView[i])
			if err != nil {
				projectionErrs[i] = err
				continue
			}
			if !p.NativeIdentityOnly {
				// A version-compatible peer may return a full descriptor.
				sourceView[i] = source[i]
				continue
			}
			if p.NativeChunkCount == nil || *p.NativeChunkCount < 0 ||
				p.VersionID == "" || p.PublicationSequence == 0 || !descriptorIdentity(p).known ||
				(p.Size == 0) != (*p.NativeChunkCount == 0) || uint64(*p.NativeChunkCount) > uint64(p.Size) {
				projectionErrs[i] = errors.New("native source projection omitted valid count or publication")
				continue
			}
			projected[i] = p
			if to[i].Status != http.StatusNotFound {
				previous, err := nativeObjectDescription(to[i], destView[i])
				if err != nil {
					projectionErrs[i] = err
					continue
				}
				if same, _ := descriptorIdentity(p).match(descriptorIdentity(previous)); same {
					continue
				}
			}
			positions = append(positions, i)
			fullView = append(fullView, source[i])
		}
		if len(fullView) != 0 {
			full, err := nativeBatchItems(cfg.Source, nativeBatchDescribe, fullView)
			if errors.Is(err, errNativeBatchSize) {
				return nativeSourceIdentityWidth(err, positions, len(source))
			}
			if err != nil {
				return err
			}
			for j, item := range full {
				i := positions[j]
				desc, err := nativeObjectDescription(item, source[i])
				if err == nil && !sameProjectedNativeSource(projected[i], desc) {
					err = errors.New("native source changed between identity and full description")
				}
				projectionErrs[i] = err
				projected[i] = desc
			}
		}
	}
	var unique []syncChunkDescriptor''')
m=edit(m,'''		desc, err := nativeObjectDescription(item, source[i])
		if err != nil {
			markFailure''','''		var desc syncObjectDescriptor
		var err error
		if projected != nil && (sourceView[i].IdentityOnly || projectionErrs[i] != nil) {
			desc, err = projected[i], projectionErrs[i]
		} else {
			desc, err = nativeObjectDescription(item, source[i])
		}
		if err != nil {
			markFailure''')
s=s[:a]+m+s[b:]
s=edit(s,'''		result.Stats.TotalChunks += len(desc.Chunks)
		result.Stats.ChunksReused += len(desc.Chunks)
		result.Stats.Unchanged++''','''		n := len(desc.Chunks)
		if desc.NativeIdentityOnly && desc.NativeChunkCount != nil {
			n = *desc.NativeChunkCount
		}
		result.Stats.TotalChunks += n
		result.Stats.ChunksReused += n
		result.Stats.Unchanged++''')
Path(sys.argv[2]).write_text(s)
