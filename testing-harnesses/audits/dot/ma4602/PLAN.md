# MA4602: test the directory-walk candidate outside the wide-file case
Compare both implementations in one rotated native process with
small packed-like, directory-dense and wide mostly-file layouts.
Check the exact synced directory order independently before measuring.
Measure elapsed and heap allocation separately; do not promote
a common-case throughput claim from the large positive fixture.
