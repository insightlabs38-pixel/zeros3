"""A local Spark with Iceberg 1.10 whose catalog j writes to a ZeroS3 server. Jars: iceberg-spark-runtime-3.5_2.12, iceberg-aws-bundle, sqlite-jdbc."""
from pyspark.sql import SparkSession


def spark(work, url, jars="/opt/jars/ice.jar,/opt/jars/aws.jar,/opt/jars/sqlite.jar", warehouse="s3://lake/wh"):
    c = "spark.sql.catalog."
    b = (SparkSession.builder.master("local[3]").config("spark.jars", jars).config("spark.driver.memory", "3g").config("spark.ui.enabled", "false")
         .config("spark.sql.extensions", "org.apache.iceberg.spark.extensions.IcebergSparkSessionExtensions").config("spark.sql.shuffle.partitions", "3")
         .config(c + "h", "org.apache.iceberg.spark.SparkCatalog").config(c + "h.type", "hadoop").config(c + "h.warehouse", work + "/wh")
         .config(c + "j", "org.apache.iceberg.spark.SparkCatalog").config(c + "j.type", "jdbc").config(c + "j.uri", "jdbc:sqlite:" + work + "/j.db")
         .config(c + "j.warehouse", warehouse).config(c + "j.io-impl", "org.apache.iceberg.aws.s3.S3FileIO").config(c + "j.s3.endpoint", url)
         .config(c + "j.s3.path-style-access", "true").config(c + "j.client.region", "us-east-1").getOrCreate())
    b.sparkContext.setLogLevel("ERROR")
    return b


def metadata(sp, table):
    return sp.sql(f"select file from {table}.metadata_log_entries order by timestamp desc limit 1").collect()[0][0]
