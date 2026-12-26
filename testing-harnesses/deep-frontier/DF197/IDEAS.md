# Ideas beyond DF197

1. **Container layers and tar files into a tree.** `tree export -tar` has no counterpart. With devices, attributes and the `put` operation, a tar stream could become a generation without being unpacked on a host,
   and an image's layers the generations of one tree (whiteouts are the 0:0 devices that trees now hold). DF198 builds a registry; this would be the general form.
2. **A mount far from the server.** The map a sync keeps is all that a read-only mount needs besides chunks. Such a client would show any generation of a remote tree with names and attributes from local memory, and
   prove what it reads. Writing would need the server to tell caches of changes.
3. **Notes on generations.** Volumes have them (DF176). A tree's generation could say which host, command and time it is a backup of; `keep` could then follow days and weeks, as backup tools do.
4. **ACLs that a mount enforces.** The kernel does it if the server announces FUSE_POSIX_ACL, but then the server must derive modes from ACLs and apply default ACLs to new files.
