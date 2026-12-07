Base: MA296 selected overlay on closed DF47, zeros3.go SHA-256 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Apply patches/observation-only.patch in a disposable test overlay; then copy code/ma299_distribution_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2 and GOGC=73, CPUs 5,6, ext4 scratch.

    go test -v -count=1 -run '^TestMA299RemoteNativeReadGeometry$' .

Uses native DF22/DF38 helper fixtures, real store-generated stubs, and the signed client of a loopback ZeroS3 server. Observe bytes arriving at the public cached remote read function, not decoded output or actual transmitted bytes. Every row: object bytes, requested bytes (0 means whole), pass, verified request count, within one page, multiple pages, uncached calls, raw requested bytes, actual backend GET count and page hits. No format or write-path change.
