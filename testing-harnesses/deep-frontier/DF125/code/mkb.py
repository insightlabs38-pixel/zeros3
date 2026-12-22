import boto3; from botocore.client import Config
boto3.client("s3",endpoint_url="http://127.0.0.1:19882",aws_access_key_id="panel",aws_secret_access_key="panelpanel",region_name="us-east-1",config=Config(signature_version="s3v4",proxies={})).create_bucket(Bucket="live")
