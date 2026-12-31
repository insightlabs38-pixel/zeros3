unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
A=(--aws-sigv4 aws:amz:us-east-1:s3 --user AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01 -H "x-amz-content-sha256: UNSIGNED-PAYLOAD")
