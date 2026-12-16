# MA4304: one exact scoped-and-opaque Parquet port artifact

MA4266 and MA4294 both touch the typed range entry. Recompose their
nonoverlapping verified logic and explicitly use the scoped recipe
parser with the verified opaque range path, in one pristine producer
stamp. The fixture and source identities are pinned. Do not stack
the old patches or add their separate performance numbers.

A new 193-column DuckDB mixed fixture includes 1,536 explicit scalar
layouts and nine opaque nested pages. Its 119-byte typed-to-opaque
crossing builds only one applicable explicit layout in the scoped
decoder while validating every layout. Five signed typed ranges and
the whole-file control matched exactly. Parent regressions cover
three alternate decoder families, pure metadata/cache cases, short
and above-cap crossings, two direct payload geometries and the
multi-chunk fallback, with exact source counts and error/write order.

Normal/race, one clean producer stamp, both Linux architectures and
exact forward/inverse pass. [MA4282](../ma4282/README.md) measures
the scoped parser alone and [MA4288](../ma4288/README.md) measures
the borrowed direct input alone; this composition qualifies correctness,
not a new throughput claim. Audit branch only, no default change.
