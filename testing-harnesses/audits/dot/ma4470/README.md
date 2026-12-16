# MA4470: exact authenticated Bloom-boundary split wins this cold path
Two genuine high-cardinality Parquet fixtures (40 filters each).
Three variants: incumbent whole gap; fully authenticated components
at validated Bloom interval boundaries; fixed 32 KiB components.
All 480 signed structural ranges across the variants and whole objects
were byte-exact, ordinary and race. Independently measured fresh
direct representation ReadAt bytes (recipe plus authenticated source,
not remote transfer):

| File | Whole-gap full filters | Bloom-aligned full filters | Fixed 32 KiB full filters |
|---|---:|---:|---:|
| Dispersed | 21,969,840 | 1,542,264 | 2,801,136 |
| Clustered | 12,964,480 | 1,340,777 | 2,514,683 |

Header-only also matched exact bytes; aligned had the same byte totals
as full filters because each complete component is authenticated. Recipe
bytes grew by 1,035/1,447 respectively. The raw log `components` field
counts outer descriptors, not inner component fan-out; follow-up counts
inner frame segments explicitly. MA4472 validates the clean bounded
producer patch and MA4474 separately checks the pristine reader and size.
