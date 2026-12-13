from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('''				writeSyncError(w, http.StatusRequestEntityTooLarge, "BatchTooLarge", "split this batch to fit the descriptor response limit")''','''				writeSyncJSON(w, http.StatusRequestEntityTooLarge, nativeDescribeBatchLimitReply{
					syncErrorBody: syncErrorBody{Code:"BatchTooLarge", Message:"split this batch to fit the descriptor response limit"},
					FittingPrefix:i,
				})''')
once('var errNativeBatchSize = errors.New("native batch exceeds the control message limit")','''var errNativeBatchSize = errors.New("native batch exceeds the control message limit")

type nativeDescribeBatchLimitReply struct {
	syncErrorBody
	FittingPrefix int `json:"fitting_prefix,omitempty"`
}

type nativeDescribeBatchSizeError struct{prefix int}
func (e *nativeDescribeBatchSizeError) Error() string { return errNativeBatchSize.Error() }
func (e *nativeDescribeBatchSizeError) Unwrap() error { return errNativeBatchSize }

func nativeDescribeRetryWidth(err error,n int) int {
	var h *nativeDescribeBatchSizeError
	if errors.As(err,&h) && h.prefix>0 && h.prefix<n {
		return h.prefix
	}
	return max(1,n/2)
}''')
once('''	if resp.StatusCode == http.StatusRequestEntityTooLarge {
		return output, errNativeBatchSize
	}''','''	if resp.StatusCode == http.StatusRequestEntityTooLarge {
		if path==nativeBatchDescribe {
			var hint nativeDescribeBatchLimitReply
			if json.Unmarshal(reply,&hint)==nil && hint.Code=="BatchTooLarge" &&
				hint.FittingPrefix>0 && hint.FittingPrefix<len(items) {
				return output,&nativeDescribeBatchSizeError{hint.FittingPrefix}
			}
		}
		return output, errNativeBatchSize
	}''')
once('''			if errors.Is(w.err, errNativeBatchSize) && n > 1 {
				width = n / 2''','''			if errors.Is(w.err, errNativeBatchSize) && n > 1 {
				width = nativeDescribeRetryWidth(w.err,n)''')
once('''		if errors.Is(err, errNativeBatchSize) && n > 1 {
			width = n / 2''','''		if errors.Is(err, errNativeBatchSize) && n > 1 {
			width = nativeDescribeRetryWidth(err,n)''')
a=s.index('func planNativeReplWindow(');b=s.index('// runNativeReplWindow',a)
m=s[a:b]
old='''	<-described
	if err != nil {'''
assert m.count(old)==1
m=m.replace(old,'''	<-described
	if errors.Is(err,errNativeBatchSize) && errors.Is(toErr,errNativeBatchSize) {
		return &nativeDescribeBatchSizeError{min(nativeDescribeRetryWidth(err,len(source)),nativeDescribeRetryWidth(toErr,len(dest)))}
	}
	if err != nil {''')
Path(sys.argv[2]).write_text(s[:a]+m+s[b:])
