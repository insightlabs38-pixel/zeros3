"""Post-result alternative to uploadfilter, not an additional stacked patch."""
from pathlib import Path
import difflib,sys

base=Path(sys.argv[1]).read_text()
candidate=Path(sys.argv[2]).read_text()
out=Path(sys.argv[3]);out.parent.mkdir(exist_ok=True,parents=True)
minimum=int(sys.argv[4]) if len(sys.argv)>4 else 512

old='''	slices.SortFunc(out, func(a, b *multipartUpload) int {
		if cmp := strings.Compare(a.key, b.key); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.uploadID, b.uploadID)
	})'''
assert candidate.count(old)==1
candidate=candidate.replace(old,'''	// Only flat listings can use a bounded prefix of the upload stream:
	// delimiter groups may consume arbitrarily many underlying uploads.
	if len(out) >= MINIMUM && delimiter == "" && maxUploads <= 128 && len(out) > maxUploads+1 {
		out = firstFlatUploads(out, maxUploads+1)
	}
	slices.SortFunc(out, compareMultipartUploads)'''.replace('MINIMUM',str(minimum)))
anchor='// multipartETag implements S3'
assert candidate.count(anchor)==1
candidate=candidate.replace(anchor,'''func compareMultipartUploads(a, b *multipartUpload) int {
	if cmp := strings.Compare(a.key, b.key); cmp != 0 {
		return cmp
	}
	return strings.Compare(a.uploadID, b.uploadID)
}

// firstFlatUploads keeps the k lexically smallest pointers in-place. A
// max-heap makes the boundary look-up constant time. The caller sorts only
// the selected pointers and requests one extra to detect truncation.
func firstFlatUploads(out []*multipartUpload, k int) []*multipartUpload {
	top := out[:k]
	sift := func(i int) {
		for {
			child := 2*i + 1
			if child >= k {
				return
			}
			if child+1 < k && compareMultipartUploads(top[child], top[child+1]) < 0 {
				child++
			}
			if compareMultipartUploads(top[i], top[child]) >= 0 {
				return
			}
			top[i], top[child] = top[child], top[i]
			i = child
		}
	}
	for i := k/2 - 1; i >= 0; i-- {
		sift(i)
	}
	for _, next := range out[k:] {
		if compareMultipartUploads(next, top[0]) < 0 {
			top[0] = next
			sift(0)
		}
	}
	return top
}

'''+anchor)
out.write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),candidate.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))
