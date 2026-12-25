# Held-out set, fixed before its fetch

Families: collections.tsv, chosen by name, none used in this part's development; `NAME-1` is the first release alone. Engine: the commit that adds this file against the pin bf6bbafe.
Lab: `mix.sh`, DF168's scheduler on a moved clock, 60 days with 60 quiet ones, one run at a time for CPU. Arrivals: raw (as S3 PUTs), `w` (every chunk through the native stream as `gocache` codes it), `h` (every second object so).
Mixes: h-first, h-kept, h-win (sliding windows), h-opaque (control: wheels and fonts). `cli.sh`: real binaries, first release of each family by replicate and by bundle, offline `repack -apply`.
Build cache: `go vet ./...` of client_golang v1.22.0 and v1.23.0 through `gocache run`, then `repack -apply` of copies. Reads: ranges on kept stores (DF168's TestDF168Ranges).

Expected:
1. Wire arrivals, h-first: end at least 8% below the pin and within 3% of raw arrivals. h-kept: end and mean at least 5% below the pin.
2. Raw arrivals: size within 1.5% of the pin, CPU within 10%.
3. h-opaque: size within 1% and written bytes within 5% of the pin, any arrival.
4. Wire arrivals: written bytes and maintenance CPU at most 15% above the pin on h-kept and h-win.
5. cli.sh: text families by wire and bundle at least 25% below the pin, within 10% of raw. Everything verifies deep with the pin's binary.
6. Build cache at least 15% smaller than the pin's after a repack.
7. Cold 4 KiB ranges of wire arrivals: p50 within 10% of the same store with raw arrivals.
Nothing is tuned after the first run.
