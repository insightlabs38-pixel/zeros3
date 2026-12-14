# MA3116 · Standalone checked projection of one archived version

Persisted lookup now materializes only the chosen history entry while
still checking the whole encoded row. Earlier validation, first-match
precedence, overlay handling, error routing, and namespace locking
stay intact. No format or persistent index change.

Twenty-six focused and twenty-six race groups passed. Each phase
matched 240 persisted lookups, three exact restored objects after
reopen, five signed historical replication descriptors and one signed
missing version. Seven encoding/validation controls covered complete
rows and invalid trailing data. Both Linux builds and exact reapply
passed. Engine `fbbd717c7588e52b3af696e0524ac6716f380936`.

Apply separately to exact DF94-close. MA3108's 10× measured result is
for warm lookup at 512 versions, not whole replication throughput.
