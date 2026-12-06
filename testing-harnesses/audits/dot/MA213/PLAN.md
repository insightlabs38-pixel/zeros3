# MA213: Can existing V4 readers adopt sparse alignment gaps?
Prove MA212's geometry model by constructing an existing-format alternate
generation in disposable store clones only. Update page offsets and
checksummed trailer, preserve page bytes, IDs, branch semantics and journal
binding. Test three observed edit profiles and bounded gap budgets using the
stock overlay reader, old reader pinned over rename, version and payload
comparisons, zero-gap A/A control and ext4 logical/physical receipts.
No production writer change or reflink assumption.
