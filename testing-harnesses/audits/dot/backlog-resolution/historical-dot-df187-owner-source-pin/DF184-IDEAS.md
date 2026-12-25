# Beyond DF184
- **A credential per owner.** The view is already a function of the signed path. A key pair that is good for one prefix only would make it access control, and needs its own threat model: what timing, sizes and errors tell.
- **Bucket names per owner.** RGW gives each tenant its own names. Here the name is in journal, snapshots and copies of them; the view could translate names (`docs` to a stored one) without touching any of these.
- **Moving an owner between running servers.** Members by `transfer`, the record last, then `attach`: as captures travel. It would follow a checkpoint, and a second one for what changed.
