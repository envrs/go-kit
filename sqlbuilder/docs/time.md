# Working with time.Time

By default when interpolating `time.Time` (and `*time.Time`) `sqlbuilder` will convert it `UTC` before interpolating.

## Why?

For most use cases `UTC` should be preferred, if a timezone is specified it is usually ignored silently by `postgres` and `mysql` unless you configure your DB to run in a different timezone, leading to unexpected behavior.

## How to use a different default timezone?
`sqlbuilder` provides a **_global_** configuration settings to set the [location](https://golang.org/pkg/time/#Location) to convert all timestamps to.

To change the default timezone to covert time instances to you can use [`sqlbuilder.SetTimeLocation`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder#SetTimeLocation) to change the default timezone.

In the following example the default value `UTC` is used.

```go
created, err := time.Parse(time.RFC3339, "2019-10-01T15:01:00Z")
if err != nil {
	panic(err)
}

ds := sqlbuilder.Insert("test").Rows(sqlbuilder.Record{
	"address": "111 Address",
	"name":    "Bob Yukon",
	"created": created,
})
```

Output:
```
INSERT INTO "test" ("address", "created", "name") VALUES ('111 Address', '2019-10-01T15:01:00Z', 'Bob Yukon')
```

In the following example `UTC` is overridden to `Asia/Shanghai`

```go
loc, err := time.LoadLocation("Asia/Shanghai")
if err != nil {
	panic(err)
}

sqlbuilder.SetTimeLocation(loc)

created, err := time.Parse(time.RFC3339, "2019-10-01T15:01:00Z")
if err != nil {
	panic(err)
}

ds := sqlbuilder.Insert("test").Rows(sqlbuilder.Record{
	"address": "111 Address",
	"name":    "Bob Yukon",
	"created": created,
})
```

Output:
```
INSERT INTO "test" ("address", "created", "name") VALUES ('111 Address', '2019-10-01T23:01:00+08:00', 'Bob Yukon')
```



