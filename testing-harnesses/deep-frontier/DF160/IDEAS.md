# Beyond DF160

- **Changed blocks between generations as an NBD metadata context** (`x-zeros3:since:N`, like qemu's dirty bitmaps): the map diff already exists for incremental
  bundles. qemu-img and libnbd could then take incremental backups of a volume without reading what did not change.
- **Faster sequential ingest.** The checkpoint commits one frozen layer at a time; hashing and compressing the next one meanwhile would help every writer, not only NBD.
- **mTLS over TCP** by STARTTLS with required client certificates, if a consumer appears that can run neither `zeros3 nbd` nor ssh.
