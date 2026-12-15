# MA3764: price a serial one-read verifier at actual zero-cache adoption

MA3748 halved logical bytes on a 6.27 MB generation, with lower
allocation in the serial route but no reliable isolated time win.
Check if that survives real Store open, journal binding and suffix
replay. The experimental route activates only with the application
page cache disabled; it does not seed or change the 16 MiB control.
Use a reusable page buffer and iterate existing table directories
without a second page roster. Read and hash all gap/tail bytes and
preserve digest-error priority before reporting structural errors.

Measure whole open allocation and logical process read bytes, not
cold device reads. Use exact reopened history, checkpoint identity
and untouched journal as gates. Qualifying a permanent change needs
separate ordinary/race, recovery and old-format checks.
