# MA4026: use the real serving model path as the entropy baseline

LR964 uses the independent pack writer, not the existing kind-8
model representation with byte planes, CDC, per-tensor metadata,
and much larger windows. Assemble valid inert Safetensors
wrappers from the same three real BF16 slice families and compare
fresh CDC stores against authentic committed kind-8 stores after
physical reclaim. Count total file bytes, regular-file ext4 blocks,
and kind-8 codec source bytes separately; check whole and range
signatures after reopen and actual representation identity.
The samples aren't whole checkpoints, and no format change follows
from comparing an experimental length estimate to a deployed path.

After the run we verified that its storage directories inherited
compiler TMPDIR (tmpfs). Treat the initial allocated block
measurements accordingly; MA4056 explicitly locates them on ext4.
