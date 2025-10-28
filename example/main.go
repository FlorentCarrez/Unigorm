package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"github.com/FreeUnicornWare/Unigorm/sql/query"
)

func main() {
	db, err := sql.Open("sqlite3", "example.db")

	if err != nil {
		panic(err)
	}

	sqlQuery := query.NewRawQuery[query.DefaultConfig](db).
		SelectDistinct(query.Field("id"), query.Field("name"), query.Field("role_id")).
		From(query.Table("user")).
		Join(
			query.INNER, query.TableAs("user_role", "role"),
			query.Eq(query.Field("role.user_id"), query.Field("id")),
		).
		Where(
			query.Eq(query.Field("role_id"), query.Field("role.id")), // and
			query.Eq(query.Field("id"), query.Literal(42)),
		).
		End()

	fmt.Println(sqlQuery)

}
