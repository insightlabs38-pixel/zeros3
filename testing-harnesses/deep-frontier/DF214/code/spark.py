"""Spark with Iceberg's own runtime (Java), the reference implementation. JARS: iceberg-spark-runtime, iceberg-aws-bundle, sqlite-jdbc."""
import os
def session(url, work, jars):
    os.environ.pop("JAVA_TOOL_OPTIONS", None); os.environ["AWS_REGION"] = "us-east-1"
    from pyspark.sql import SparkSession
    c = "spark.sql.catalog.c"
    b = SparkSession.builder.master("local[2]").appName("df214").config("spark.jars", ",".join(jars)).config("spark.ui.enabled", "false").config("spark.sql.session.timeZone", "UTC")
    for k, v in {"spark.sql.extensions": "org.apache.iceberg.spark.extensions.IcebergSparkSessionExtensions", c: "org.apache.iceberg.spark.SparkCatalog",
                 c + ".catalog-impl": "org.apache.iceberg.jdbc.JdbcCatalog", c + ".uri": f"jdbc:sqlite:{work}/cat.db", c + ".jdbc.user": "u", c + ".jdbc.password": "p", c + ".jdbc.schema-version": "V1",
                 c + ".warehouse": "s3://tables/wh", c + ".io-impl": "org.apache.iceberg.aws.s3.S3FileIO", c + ".s3.endpoint": url, c + ".s3.path-style-access": "true",
                 c + ".s3.access-key-id": "ak", c + ".s3.secret-access-key": "secretkey", c + ".client.region": "us-east-1", c + ".cache-enabled": "false"}.items(): b = b.config(k, v)
    s = b.getOrCreate(); s.sparkContext.setLogLevel("ERROR")
    return s
