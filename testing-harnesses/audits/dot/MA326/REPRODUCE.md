Use MA323 raw zeros3.go SHA-256 db23e529809bddab2563d7bbe4584acd71f9b13bae19941f8a256623d87630f4.
Copy code/*_test.go to full closed DF47 root test suite. Go 1.27,
GOMAXPROCS=2, GOGC=73, CPUs 3,4, local ext4, GOFLAGS='-p=1 -buildvcs=false'.

    go test -short -v -count=1 -run '^TestMA326SignedSyncPairs$' .

Arms 0 and 2 original stages extracted from MA321/322/323 stock comparators;
1 selected. Native warm preload uses identical selected sync outside timing,
writes to real signed in-process store, and verifies output after each timed
call. First helper build receipt preserves the missing import of the stock
scan function before correcting test-file setup.
