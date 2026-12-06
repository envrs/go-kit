package config

import (
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/bigquery"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/clickhouse"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/databricks"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/fabric"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/maxcompute"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/mysql"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/postgres"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/redshift"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/snowflake"
	"github.com/khulnasoft/go-kit/sqlconnect/sqlconnect/internal/trino"
)

type (
	BigQuery     = bigquery.Config
	ClickHouse   = clickhouse.Config
	Databricks   = databricks.Config
	Fabric       = fabric.Config
	MaxCompute   = maxcompute.Config
	Mysql        = mysql.Config
	Postgres     = postgres.Config
	Redshift     = redshift.PostgresConfig
	RedshiftData = redshift.Config
	Snowflake    = snowflake.Config
	Trino        = trino.Config
)
