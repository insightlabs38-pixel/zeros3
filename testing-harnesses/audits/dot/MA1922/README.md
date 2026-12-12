# MA1922: Qualify bounded similarity catalog verification

Keep the original size, regular-file, generation, header, ordinal,
nonnegative length and full SHA checks. Small catalogs size the existing
buffer from validated bytes; large catalogs batch the exact row checks
using the older MA55 idea. Retain the row-wise lane for intermediate
sizes, and check the complete prefix before returning any short-read
error. No file format, trust or publication change.

[MA1920](../MA1920/) found ~66.2→4.78 kB allocated per proof on 4- and
64-row catalogs. The historical batching factor used 4.15 vs 4.96 ms
CPU at 131,072 rows. These are verifier results. Six focused and five
race checks pass, including refresh, reactivation and publication
recovery plus the 32,768-row threshold neighbors. Exact zero-fuzz apply,
unchanged producer sums, and both Linux builds are recorded adjacent.
