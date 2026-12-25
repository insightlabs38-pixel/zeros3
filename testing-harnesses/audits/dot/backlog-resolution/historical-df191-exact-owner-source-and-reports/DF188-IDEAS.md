# Beyond DF188
- **S3's RenameObject.** `PUT /key?renameObject` with `x-amz-rename-source` and a client token is one move of a transaction. SDKs send it only to directory buckets, with session credentials, which the server would have to offer.
- **Typed roots in a transaction.** A tree's or volume's new generation and the object that names it at one instant: their roots are files, so the record would have to name them and recovery to publish them.
- **A condition on what a prefix holds.** Scope catalogs (DF182) commit to a scope's state; "still snapshot X" would be a condition for read-modify-write of whole prefixes, checked by the changes since.
