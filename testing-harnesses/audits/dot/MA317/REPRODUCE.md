Base MA313 raw zeros3.go SHA-256 e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.
Apply patches/refill-schedule-preview.patch only for the experiment. Copy
code/*_test.go. Go 1.27, GOMAXPROCS=1, GOGC=73, CPU 5, ext4.

    go test -v -count=1 -run '^TestMA317' zeros3.go ma317_stock_test.go ma317_schedule_test.go

Arms 0 and 2 use the same selected branch implementation; 1 scheduled
refills; 3 independently extracted local branch reference. Native snippets
are original source ranges outside the candidate hunk.
