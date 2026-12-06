# Reproduce LR107

Start with the exact MA169 preview, SHA-256
52b7ed9ca98d867bbb1da6cacfc861cd3316ffecf0c46669733703fbe0a7ec7f.
Generate the LR106 sync taps and gofmt, then run LR107 code/gen.py on
that source and gofmt again. Add code/gap_test.go plus MA169's
code/put_test.go and code/wrapper_test.go to a scratch Go 1.27 module.
Run TestLR107NativeAckGaps on 2 and 4 pinned CPUs with GOMAXPROCS matched.
Modes 0/1 existing/MA169 ambient; 2/3 existing/MA169 with 250 µs requested
sleep per journal Sync. Run code/summarize.py on the two logs.
TestLR107FenceAfterApply only requires the uninstrumented MA169 engine,
the two wrappers, and code/fence_test.go. Run plain and -race.
The experiments use new temporary stores and verified native J2 groups.
