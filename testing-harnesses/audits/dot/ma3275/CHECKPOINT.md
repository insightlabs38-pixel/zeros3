# MA3275 stock signed control checkpoint

All three ordinary repeats matched exact signed 206 Content-Range
and bytes for 16 concurrent reads plus a warm control. With the
serving chunk cache disabled, two independent identical alternates
finished two clients before the intentionally held owner. With the
ordinary cache enabled, promotion to a full chunk produced a
different follow-on origin range; one exact alternate finished one
client early. This validates the control and fixture, not a new
serving policy or a claim about ordinary production frequency.
Comparative grouped and race runs remain in progress.
