# MA4346: avoid repeated word tests on the same escaped bytes
MA4330's ordinary escaped-key shape shows additional CPU when
overlapping failed probes repeat after each scalar step. Compare
stock, original word probe, an 8-byte minimum back-off after
failure, and a diagnostic 32-byte back-off only for high ASCII
bits. Byte encoder and UTF-8 fallback remain identical. Retain
the native signed input and arbitrary-byte conformance; do not
select a branch from logical word yields or one shape alone.
