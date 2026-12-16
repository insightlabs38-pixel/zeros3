# MA4106: larger row-preserving ZN7 eligibility holdout

The actual MA4076 CDC/serving controls had complete real
trajectory data for three selected tensors, but each wrapper
was under the stock 1 MiB ZN7 threshold. Zero options there is
not an adoption result for eligible checkpoints. Build roughly
1.5 MiB minimal wrappers from the same immutable public revisions,
preserving whole contiguous rows, column shape, dtype and tensor
positions across three versions each. Verify all input ranges.
Compare actual ext4 retained bytes for CDC, ordinary serving with
ZN7 disabled, and unforced stock serving with the same options.
Do not require ZN7 to be offered/admitted if other normal eligibility
fails; report options/declines, actual published depth, exact signed
current and direct archived reads, and prior closed behavior.
