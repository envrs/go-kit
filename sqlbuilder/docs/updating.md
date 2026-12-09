# Updating

* [Create a UpdateDataset](#create)
* Examples
  * [Set with `sqlbuilder.Record`](#set-record)
  * [Set with struct](#set-struct)
  * [Set with map](#set-map)
  * [Multi Table](#from)
  * [Where](#where)
  * [Order](#order)
  * [Limit](#limit)
  * [Returning](#returning)
  * [SetError](#seterror)
  * [Executing](#executing)

<a name="create"></a>
To create a [`UpdateDataset`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset)  you can use

**[`sqlbuilder.Update`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#Update)**

When you just want to create some quick SQL, this mostly follows the `Postgres` with the exception of placeholders for prepared statements.

```go
ds := sqlbuilder.Update("user").Set(
    sqlbuilder.Record{"first_name": "Greg", "last_name": "Farley"},
)
updateSQL, _, _ := ds.ToSQL()
fmt.Println(insertSQL, args)
```
Output:
```
UPDATE "user" SET "first_name"='Greg', "last_name"='Farley'
```

**[`SelectDataset.Update`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#SelectDataset.Update)**

If you already have a `SelectDataset` you can invoke `Update()` to get a `UpdateDataset`

**NOTE** This method will also copy over the `WITH`, `WHERE`, `ORDER`, and `LIMIT` clauses from the update

```go
ds := sqlbuilder.From("user")

updateSQL, _, _ := ds.Update().Set(
    sqlbuilder.Record{"first_name": "Greg", "last_name": "Farley"},
).ToSQL()
fmt.Println(insertSQL, args)

updateSQL, _, _ = ds.Where(sqlbuilder.C("first_name").Eq("Gregory")).Update().Set(
    sqlbuilder.Record{"first_name": "Greg", "last_name": "Farley"},
).ToSQL()
fmt.Println(insertSQL, args)
```
Output:
```
UPDATE "user" SET "first_name"='Greg', "last_name"='Farley'
UPDATE "user" SET "first_name"='Greg', "last_name"='Farley' WHERE "first_name"='Gregory'
```

**[`DialectWrapper.Update`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#DialectWrapper.Update)**

Use this when you want to create SQL for a specific `dialect`

```go
// import _ "github.com/khulnasoft/go-kit/sqlbuilder/dialect/mysql"

dialect := sqlbuilder.Dialect("mysql")

ds := dialect.Update("user").Set(
    sqlbuilder.Record{"first_name": "Greg", "last_name": "Farley"},
)
updateSQL, _, _ := ds.ToSQL()
fmt.Println(insertSQL, args)
```
Output:
```
UPDATE `user` SET `first_name`='Greg', `last_name`='Farley'
```

**[`Database.Update`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#DialectWrapper.Update)**

Use this when you want to execute the SQL or create SQL for the drivers dialect.

```go
// import _ "github.com/khulnasoft/go-kit/sqlbuilder/dialect/mysql"

mysqlDB := //initialize your db
db := sqlbuilder.New("mysql", mysqlDB)

ds := db.Update("user").Set(
    sqlbuilder.Record{"first_name": "Greg", "last_name": "Farley"},
)
updateSQL, _, _ := ds.ToSQL()
fmt.Println(insertSQL, args)
```
Output:
```
UPDATE `user` SET `first_name`='Greg', `last_name`='Farley'
```

### Examples

For more examples visit the **[Docs](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset)**

<a name="set-record"></a>
**[Set with `sqlbuilder.Record`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Set)**

```go
sql, args, _ := sqlbuilder.Update("items").Set(
	sqlbuilder.Record{"name": "Test", "address": "111 Test Addr"},
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address"='111 Test Addr',"name"='Test' []
```

<a name="set-struct"></a>
**[Set with Struct](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Set)**

```go
type item struct {
	Address string `db:"address"`
	Name    string `db:"name"`
}
sql, args, _ := sqlbuilder.Update("items").Set(
	item{Name: "Test", Address: "111 Test Addr"},
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address"='111 Test Addr',"name"='Test' []
```

With structs you can also skip fields by using the `skipupdate` tag

```go
type item struct {
	Address string `db:"address"`
	Name    string `db:"name" sqlbuilder:"skipupdate"`
}
sql, args, _ := sqlbuilder.Update("items").Set(
	item{Name: "Test", Address: "111 Test Addr"},
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address"='111 Test Addr' []
```

If you do not want to update the database field when the struct field is a nil pointer you can use the `omitnil` tag.
This allows a struct of pointers to be used to represent partial updates where nil pointers were not changed.

```go
type item struct {
    FirstName string  `db:"first_name" sqlbuilder:"omitnil"`
    LastName  string  `db:"last_name" sqlbuilder:"omitnil"`
    Address1  *string `db:"address1" sqlbuilder:"omitnil"`
    Address2  *string `db:"address2" sqlbuilder:"omitnil"`
    Address3  *string `db:"address3" sqlbuilder:"omitnil"`
}
address1 := "113 Test Addr"
var emptyString string
sql, args, _ := sqlbuilder.Update("items").Set(
    item{
        FirstName: "Test First Name",
        LastName:  "",
        Address1:  &address1,
        Address2:  &emptyString,
        Address3:  nil, // will omit nil pointer
    },
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address1"='113 Test Addr',"address2"='',"first_name"='Test First Name',"last_name"='' []
```

If you do not want to update the database field when the struct field is a zero value (including nil pointers) you can
use the `omitempty` tag.

Empty embedded structs implementing the `Valuer` interface (eg. `sql.NullString`) will also be omitted.

```go
type item struct {
    FirstName string  `db:"first_name" sqlbuilder:"omitempty"`
    LastName  string  `db:"last_name" sqlbuilder:"omitempty"`
    Address1  *string `db:"address1" sqlbuilder:"omitempty"`
    Address2  *string `db:"address2" sqlbuilder:"omitempty"`
    Address3  *string `db:"address3" sqlbuilder:"omitempty"`
}
address1 := "114 Test Addr"
var emptyString string
sql, args, _ := sqlbuilder.Update("items").Set(
    item{
        FirstName: "Test First Name",
        LastName:  "", // will omit zero field
        Address1:  &address1,
        Address2:  &emptyString,
        Address3:  nil, // will omit nil pointer
    },
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address1"='114 Test Addr',"address2"='',"first_name"='Test First Name' []
```

If you want to use the database `DEFAULT` when the struct field is a zero value you can use the `defaultifempty` tag.

```go
type item struct {
	Address string `db:"address"`
	Name    string `db:"name" sqlbuilder:"defaultifempty"`
}
sql, args, _ := sqlbuilder.Update("items").Set(
	item{Address: "111 Test Addr"},
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address"='111 Test Addr',"name"=DEFAULT []
```

`sqlbuilder` will also use fields in embedded structs when creating an update.

**NOTE** unexported fields will be ignored!

```go
type Address struct {
	Street string `db:"address_street"`
	State  string `db:"address_state"`
}
type User struct {
	Address
	FirstName string
	LastName  string
}
ds := sqlbuilder.Update("user").Set(
	User{Address: Address{Street: "111 Street", State: "NY"}, FirstName: "Greg", LastName: "Farley"},
)
updateSQL, args, _ := ds.ToSQL()
fmt.Println(updateSQL, args)
```

Output:
```
UPDATE "user" SET "address_state"='NY',"address_street"='111 Street',"firstname"='Greg',"lastname"='Farley' []
```

**NOTE** When working with embedded pointers if the embedded struct is nil then the fields will be ignored.

```go
type Address struct {
	Street string
	State  string
}
type User struct {
	*Address
	FirstName string
	LastName  string
}
ds := sqlbuilder.Update("user").Set(
	User{FirstName: "Greg", LastName: "Farley"},
)
updateSQL, args, _ := ds.ToSQL()
fmt.Println(updateSQL, args)
```

Output:
```
UPDATE "user" SET "firstname"='Greg',"lastname"='Farley' []
```

You can ignore an embedded struct or struct pointer by using `db:"-"`

```go
type Address struct {
	Street string
	State  string
}
type User struct {
	Address   `db:"-"`
	FirstName string
	LastName  string
}
ds := sqlbuilder.Update("user").Set(
	User{Address: Address{Street: "111 Street", State: "NY"}, FirstName: "Greg", LastName: "Farley"},
)
updateSQL, args, _ := ds.ToSQL()
fmt.Println(updateSQL, args)
```

Output:
```
UPDATE "user" SET "firstname"='Greg',"lastname"='Farley' []
```


<a name="set-map"></a>
**[Set with Map](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Set)**

```go
sql, args, _ := sqlbuilder.Update("items").Set(
	map[string]interface{}{"name": "Test", "address": "111 Test Addr"},
).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "address"='111 Test Addr',"name"='Test' []
```

<a name="set-expressions"></a>
**[Set with Expressions](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Set)**

```go
sql, args, _ := sqlbuilder.Update("items").Set([]exp.UpdateExpression{
	sqlbuilder.C("name").Set("Test"),
	sqlbuilder.C("address").Set("111 Test Addr"),
}).ToSQL()
fmt.Println(sql, args)
```

Output:
```
UPDATE "items" SET "name"='Test',"address"='111 Test Addr' []
```

<a name="from"></a>
**[From / Multi Table](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.From)**

`sqlbuilder` allows joining multiple tables in a update clause through `From`.

**NOTE** The `sqlite3` adapter does not support a multi table syntax.

`Postgres` Example

```go
dialect := sqlbuilder.Dialect("postgres")

ds := dialect.Update("table_one").
    Set(sqlbuilder.Record{"foo": sqlbuilder.I("table_two.bar")}).
    From("table_two").
    Where(sqlbuilder.Ex{"table_one.id": sqlbuilder.I("table_two.id")})

sql, _, _ := ds.ToSQL()
fmt.Println(sql)
```

Output:
```sql
UPDATE "table_one" SET "foo"="table_two"."bar" FROM "table_two" WHERE ("table_one"."id" = "table_two"."id")
```

`MySQL` Example

```go
dialect := sqlbuilder.Dialect("mysql")

ds := dialect.Update("table_one").
    Set(sqlbuilder.Record{"foo": sqlbuilder.I("table_two.bar")}).
    From("table_two").
    Where(sqlbuilder.Ex{"table_one.id": sqlbuilder.I("table_two.id")})

sql, _, _ := ds.ToSQL()
fmt.Println(sql)
```
Output:
```sql
UPDATE `table_one`,`table_two` SET `foo`=`table_two`.`bar` WHERE (`table_one`.`id` = `table_two`.`id`)
```

<a name="where"></a>
**[Where](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Where)**

```go
sql, _, _ := sqlbuilder.Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Where(sqlbuilder.Ex{
		"a": sqlbuilder.Op{"gt": 10},
		"b": sqlbuilder.Op{"lt": 10},
		"c": nil,
		"d": []string{"a", "b", "c"},
	}).ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE "test" SET "foo"='bar' WHERE (("a" > 10) AND ("b" < 10) AND ("c" IS NULL) AND ("d" IN ('a', 'b', 'c')))
```

<a name="order"></a>
**[Order](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Order)**

**NOTE** This will only work if your dialect supports it

```go
// import _ "github.com/khulnasoft/go-kit/sqlbuilder/dialect/mysql"

ds := sqlbuilder.Dialect("mysql").
	Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Order(sqlbuilder.C("a").Asc())
sql, _, _ := ds.ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE `test` SET `foo`='bar' ORDER BY `a` ASC
```

<a name="limit"></a>
**[Order](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Limit)**

**NOTE** This will only work if your dialect supports it

```go
// import _ "github.com/khulnasoft/go-kit/sqlbuilder/dialect/mysql"

ds := sqlbuilder.Dialect("mysql").
	Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Limit(10)
sql, _, _ := ds.ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE `test` SET `foo`='bar' LIMIT 10
```

<a name="returning"></a>
**[Returning](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.Returning)**

Returning a single column example.

```go
sql, _, _ := sqlbuilder.Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Returning("id").
	ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE "test" SET "foo"='bar' RETURNING "id"
```

Returning multiple columns

```go
sql, _, _ := sqlbuilder.Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Returning("a", "b").
	ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE "test" SET "foo"='bar' RETURNING "a", "b"
```

Returning all columns

```go
sql, _, _ := sqlbuilder.Update("test").
	Set(sqlbuilder.Record{"foo": "bar"}).
	Returning(sqlbuilder.T("test").All()).
	ToSQL()
fmt.Println(sql)
```

Output:
```
UPDATE "test" SET "foo"='bar' RETURNING "test".*
```

<a name="seterror"></a>
**[`SetError`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#UpdateDataset.SetError)**

Sometimes while building up a query with sqlbuilder you will encounter situations where certain
preconditions are not met or some end-user contraint has been violated. While you could
track this error case separately, sqlbuilder provides a convenient built-in mechanism to set an
error on a dataset if one has not already been set to simplify query building.

Set an Error on a dataset:

```go
func GetUpdate(name string, value string) *sqlbuilder.UpdateDataset {

    var ds = sqlbuilder.Update("test")

    if len(name) == 0 {
        return ds.SetError(fmt.Errorf("name is empty"))
    }

    if len(value) == 0 {
        return ds.SetError(fmt.Errorf("value is empty"))
    }

    return ds.Set(sqlbuilder.Record{name: value})
}

```

This error is returned on any subsequent call to `Error` or `ToSQL`:

```go
var field, value string
ds = GetUpdate(field, value)
fmt.Println(ds.Error())

sql, args, err = ds.ToSQL()
fmt.Println(err)
```

Output:
```
name is empty
name is empty
```

<a name="executing"></a>
## Executing Updates

To execute Updates use [`sqlbuilder.Database#Update`](https://godoc.org/github.com/khulnasoft/go-kit/sqlbuilder/#Database.Update) to create your dataset

### Examples

**Executing an update**
```go
db := getDb()

update := db.Update("sqlbuilder_user").
	Where(sqlbuilder.C("first_name").Eq("Bob")).
	Set(sqlbuilder.Record{"first_name": "Bobby"}).
	Executor()

if r, err := update.Exec(); err != nil {
	fmt.Println(err.Error())
} else {
	c, _ := r.RowsAffected()
	fmt.Printf("Updated %d users", c)
}
```

Output:

```
Updated 1 users
```

**Executing with Returning**

```go
db := getDb()

update := db.Update("sqlbuilder_user").
	Set(sqlbuilder.Record{"last_name": "ucon"}).
	Where(sqlbuilder.Ex{"last_name": "Yukon"}).
	Returning("id").
	Executor()

var ids []int64
if err := update.ScanVals(&ids); err != nil {
	fmt.Println(err.Error())
} else {
	fmt.Printf("Updated users with ids %+v", ids)
}

```

Output:
```
Updated users with ids [1 2 3]
```
