# Actual offline ext4-to-Btrfs conversion
Two distinct 256 MiB source images: original ext4 and official btrfs-convert output. Source sparse file 32 MiB has 12,288 allocated host bytes and three written ranges. Both official read-only checks pass. Retain both exact original archives. This producer is distinct from mkfs rootdir, which materialized the earlier sparse source as allocated compressed zeros.
Primary reference: https://btrfs.readthedocs.io/en/stable/btrfs-convert.html ; note documented conversion and rollback limits. No modification of the original source image.
