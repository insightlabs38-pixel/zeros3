# LR98 reproduction

Use cumulative MA160 source (359bf855…dffb), Go 1.27, and a scratch
package. The two test files generate deterministic data and make
actual local files; no uploaded data or network is used. Pin
two or four CPUs if available.

```sh
GOMAXPROCS=2 go test -v -run '^TestLR98HashWorkers$'
GOMAXPROCS=4 go test -v -run '^TestLR98HashWorkers$'
GOMAXPROCS=4 GODEBUG=cpu.sha=off go test -v -run '^TestLR98HashWorkers$'
GOMAXPROCS=4 go test -race -v -run '^TestLR98ReadRoundTrips$'
```

File-backed quantities are application ReaderAt bytes/calls; warm
cache and the artificial 1 ms delay are stated separately. Measure
process CPU via getrusage on Linux. Rebuild the summary with
src/summarize.py and raw/two.log raw/four.log raw/four-shaoff.log.
