# DF133 producer-side integration: Python/NumPy and Go helpers

Accepted independent producer-side implementation, not an engine patch. DF133 already provides a native public-state declared source representation and CLI put/adopt; the backlog identified the missing producer library as the adoption bottleneck. These two small libraries write ordinary real output, generate the exact existing native recipe from producer-known state, and furnish a SHA-256 receipt. No data inference, format change, extra engine dependency, network call or credentials.

## Python example

Requires NumPy. With the supplied code on the import path:

```python
from source_producer import write_uniform_npy, write_affine_npy
import numpy as np
r = write_uniform_npy("field", np.random.Generator(np.random.PCG64DXSM(123)),
                      (4096, 4096), dtype="<f4")
print(r)
write_affine_npy("index", (1000000,), dtype=">u2", start=65000, step=17)
```

Each destination is a new directory containing array.npy, source.json, and a receipt.json completion marker. The array is a normal NumPy file. Python supports little-endian float32/float64 uniform arrays from PCG64, PCG64DXSM, Philox, and signed/unsigned integer affine arrays of widths 1/2/4/8, either byte order, with exact modular wraparound. Pending half words and Philox buffered words become small literal prefixes instead of pretending a generator is aligned. Output is streamed in bounded batches, including odd batch lengths. The library accepts caller-owned public RNG state, advances the actual NumPy producer (not a duplicate implementation), and leaves subsequent RNG output identical to ordinary generation. Other distributions/generators are not claimed.

## Go example

The independent Go module uses only the standard library:

```go
r, err := sourceproducer.WritePCG("words", rand.NewPCG(123, 456), 64<<20)
r, err = sourceproducer.WriteAffine("index", 1_000_000, 4, 13, 9, false)
```

The functions write raw data.bin, source.json and a receipt. WritePCG uses the actual Go math/rand/v2.PCG Uint64 stream, little-endian words and a partial final word where applicable; state obtained through the public MarshalBinary method, not a guessed seed. The affine producer supports widths 1/2/4/8 and either byte order. Caller owns the generator; it is not shared concurrently. Do not pass secret RNG state. A failed write can advance the caller's generator; receipt is a successful producer completion marker, not an fsync-transactional storage claim.

With an explicitly chosen ZeroS3 endpoint and bucket, the existing CLI consumes the produced recipe and receipt SHA (or independently hashes the file with -file). For example, for a local store using its configured credentials:

```text
zeros3 source put -endpoint http://127.0.0.1:9000 -recipe field/source.json -file field/array.npy s3://example/field.npy
```

Ordinary PUT remains supported. Native source economics independently determine whether a valid recipe is worth using. Existing destination folders are refused; no file is uploaded by either library.

## Empirical evidence (exact DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e)

- 28 Python receipts: PCG64/DXSM/Philox float32 and float64 across three distinct previous-state offsets, six signed/unsigned affine dtype controls, four tiny/header-only controls; exact numpy.save bytes, file digest, shape and values, and subsequent RNG output.
- 14 Go receipts: six differing pre-advanced PCG public states and partial/unaligned lengths plus eight endian/width affine controls, exact independent ordinary producers.
- Two 64 MiB producer outputs: Python independent streaming verifier exact 67,108,992 bytes (including NPY header), peak process RSS 27,104 KiB; Go independent streaming verifier raw 67,108,864 bytes, peak 8,064 KiB. These process totals include producer and independent streaming verifier; they are not storage service RSS or isolated throughput claims.
- All 44 exact receipts (139.50 MB of actual data) pass native SourceSpec whole reconstruction, signed loopback native source put or adopt, exact native manifest SHA/MD5/size, whole and eight unaligned/edge ranges, repeated declaration idempotence, reopen, and native deep verification. Native policy retains 33 as declared sources (139,407,832 logical bytes, 26,360 reported source-representation bytes, excluding manifests, physical allocation, and other store overhead); 11 stay ordinary, including tiny controls. Both large sources are retained, reported source-representation costs 699 and 832 bytes. This is actual native acceptance, not an estimated data-density projection. No blanket suite run is warranted by a standalone producer library.

## Reproduce

Python from supplied code: python test_producer.py generated; python large_producer.py generated. Go from code/go: set ZEROS3_PRODUCER79_GO_OUT to the same generated directory (absolute path), then go test -v ./... using Go1.27.0 as measured. Small Python and Go generation may run in either order, but each named folder must be new. The raw actual-recipes.json records all generated recipe and file digests without shipping data blobs. Native qualification uses the unchanged pinned owner zeros3.go and the supplied test (go test -v -run TestBacklogProducer79 zeros3.go zeros3_backlog_producer79_test.go with ZEROS3_PRODUCER79_ROOT set to generated). The first native harness compile used a helper defined only in the owner's full test set; corrected to its exact public ingest/commit flow and reran. The first resource wrapper assumed an unavailable /usr/bin/time; Python resource-based wrappers then succeeded. Raw failures and results preserved.

This resolves the DF133 producer-library entry for these concrete producer families. Further work: random distributions with explicit per-element seekability, structured or NPZ producer packaging, and downstream adoption as separate measured tasks. No native source changes, external publications or cumulative patch.
