Use MA321 raw zeros3.go SHA-256 fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.
No engine patch. Copy one of code/first or code/confirmation.
Go 1.27, GOMAXPROCS=4, GOGC=73, CPUs 5–8, ext4 workspace. Inputs read into
memory before the timed work. See each corpus row for source SHA-256.

    go test -v -count=1 -run '^TestLR179' zeros3.go lr179_anchors_test.go

Arms 0 and 2 are streamed stock; 1 resident direct stock cuts and serial
SHA; 3–5 anchor at 1/2/4 workers and hash with the same count; confirmation
arm 6 uses native resident cuts and four hash workers. No OS file-read
time, simultaneous file edits, or network timing in this result.
