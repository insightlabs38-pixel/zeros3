#!/bin/bash
# Confirmation byte panels (FROZEN.md H2/H4/H5 engine side) and the dead-bytes threshold probe on dev stores.
export LAB=/home/user/f29reuse2.test ZEROS3_F29_REUSE=0
./lab.sh def default sogsPgsDgs c-fastglob c-picomatch c-anyhow c-oxlint c-sqlite c-ext4 c-blk c-ins c-repeat
F29_SEALMIN_KIB=64 ./lab.sh defS default sogsPgsDgs c-fastglob c-picomatch c-anyhow
F29_MAXLIVE=90 ./lab.sh ml90 default sogsPgsDgs d-jquery d-coll d-wheelbin u-blk u-repeat
F29_MAXLIVE=90 F29_SEALMIN_KIB=64 ./lab.sh ml90S default sogsPgsDgs d-cratesrc d-pyreq d-gomod
