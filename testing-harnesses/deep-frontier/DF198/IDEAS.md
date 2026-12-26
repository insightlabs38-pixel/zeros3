# Ideas beyond DF198

1. **Deltas for files of trees.** The optimizer plans objects only. Layers are now files with stable names inside (`usr/local/bin/node` of one release and the next), which is the best candidate list there is; node's
   store would fall from 148 towards 85 MB. The same deltas on the wire would shrink pulls of changed programs, where 28 of 33 MB are one file.
2. **Mounting an image instead of pulling it.** Headers cost 0.4 MB and files are readable one by one. A snapshotter could mount the merged files over DF161's FUSE server and start a container after a second.
3. **Rebuilding ahead.** Exact pulls of older releases by digest are rebuilt for each host. A front end could keep what it rebuilt when a digest is asked for twice.
4. **Other compressors.** Layers of Azure Linux and of Red Hat's base need recipes of 5.5-6.4%; naming that compressor, as DF174 did for Go up to 1.26, would make them free. zstd layers have no recipe at all.
