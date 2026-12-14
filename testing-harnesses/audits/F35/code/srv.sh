#!/bin/bash
# srv.sh STORE BIN [extra serve flags...]: start a server in the f35srv cgroups (cpus 0-2), lab control on :19501.
STORE=$1; BIN=$2; shift 2
CG=/sys/fs/cgroup
sh -c "echo \$\$ > $CG/cpuset/f35srv/tasks; echo \$\$ > $CG/cpu/f35srv/tasks; echo \$\$ > $CG/memory/f35srv/tasks; echo \$\$ > $CG/blkio/f35srv/tasks; exec env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN F35_LAB_CTL=127.0.0.1:19501 ${SRVENV:-} $BIN serve -addr 127.0.0.1:19500 -access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 -store $STORE $*"
