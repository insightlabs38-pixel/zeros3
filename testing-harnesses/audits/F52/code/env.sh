# Lab environment: fixed local example credentials, never the container's AWS variables.
export LABENV="env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 AWS_REGION=us-east-1 AWS_EC2_METADATA_DISABLED=true"
