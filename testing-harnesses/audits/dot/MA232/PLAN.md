# MA232 active: committed-prefix registry mechanics

The MA231 full registry rewrites all committed locators after each
sealed slab. Trial a checksummed append chain with a separately
synced commit cursor. Appending, deliberate unpublished partial tail,
retire, re-add and invalid committed truncation checked. The tests
do not imply a new engine format or live pack authorization.

109, 718, 8192 locator fixtures. Exact full/delta/stock controls
persist each update on the same ext4 volume. At 8192, registry bytes
written 34.03 MB to .390 MB, but reopened log parses more; smaller
synced migrations are slower. Race qualification pending. Follow
with verified checkpoints and fallback/retention evidence.
