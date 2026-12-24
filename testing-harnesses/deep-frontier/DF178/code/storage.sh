# What it stores to give S3 clients the files of generations 2-4: compose (the pin's way), against names. usage: storage.sh STATE
unset $(env | grep -o '^AWS_[A-Z_]*'); s=$1; T=$(cat ho/s/$s.tree); rm -rf ho/s/$s.c; cp -r --reflink=auto ho/s/$s ho/s/$s.c; du() { command du -sB1 ho/s/$s.c | cut -f1; }
i=1; for l in mp6 dcp3 dcp4x2; do i=$((i+1)); bash serve.sh ./pin ho/s/$s.c 9100; a=$(du); t=$(date +%s%N)
v/bin/python -c "import boto3;boto3.client('s3',endpoint_url='http://127.0.0.1:9100',region_name='us-east-1',aws_access_key_id='AKIAZEROS3EXAMPLE01',aws_secret_access_key='zeros3exampleSecretKeyForM1TestingOnly01').create_bucket(Bucket='$l')"
for f in $(cd ho/l/$s/$l; find . -type f | sed 's,^\./,,'); do ./pin compose -endpoint http://127.0.0.1:9100 tree:$T@$i/$f s3://$l/$f > /dev/null; done
t=$((($(date +%s%N)-t)/1000000)); c=$(cut -d' ' -f14,15 /proc/$(cat pid.9100)/stat); bash serve.sh - x 9100; echo "$s $l: compose stores $(( ($(du)-a)/1000 )) KB of $(($(command du -sB1 ho/l/$s/$l | cut -f1)/1000)) KB, $t ms, server CPU ticks $c"; done; rm -rf ho/s/$s.c
