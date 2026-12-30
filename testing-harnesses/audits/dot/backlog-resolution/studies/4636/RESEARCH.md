# Actual offline nested Btrfs subvolumes
Official btrfs-progs 6.14 rootdir producer creates writable alpha, read-only nested alpha/nested and read-only default beta; separate ordinary directory and root file provide controls. The new source is read-only checked by official btrfs check, and original compressed image is retained with exact digest.
References: https://btrfs.readthedocs.io/en/stable/mkfs.btrfs.html ; https://btrfs.readthedocs.io/en/stable/btrfs-subvolume.html ; https://btrfs.readthedocs.io/en/stable/dev/dev-btrfs-design.html ; https://btrfs.readthedocs.io/en/stable/dev/On-disk-format.html .
A subvolume is an independent inode namespace, not a byte-level block snapshot. Original root IDs/flags and refs, not arbitrary path prefixes, are authoritative.
