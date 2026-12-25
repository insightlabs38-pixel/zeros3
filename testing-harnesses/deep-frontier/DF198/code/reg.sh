# reg.sh BINARY S3PORT REGPORT DIR : CNCF distribution registry over S3
cat > $4.yml <<Y
version: 0.1
storage:
  s3:
    accesskey: lab
    secretkey: labsecret
    region: us-east-1
    regionendpoint: http://127.0.0.1:$2
    forcepathstyle: true
    bucket: reg
    secure: false
  redirect:
    disable: true
  delete:
    enabled: true
http:
  addr: 127.0.0.1:$3
log:
  level: error
Y
curl -s -X PUT --aws-sigv4 "aws:amz:us-east-1:s3" -u lab:labsecret http://127.0.0.1:$2/reg
OTEL_TRACES_EXPORTER=none setsid $1 serve $4.yml > $4.log 2>&1 & echo $! > $4.pid
