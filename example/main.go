package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"github.com/FreeUnicornWare/Unigorm/sql/query"
)

func main() {
	db, err := sql.Open("sqlite3", "example/example1.sqlite")

	if err != nil {
		panic(err)
	}

	sqlQuery := query.NewRawQuery[query.DefaultConfig](db).
		Select(query.Field("relation.name"), query.Field("role.name"), query.Field("relation_type")).
		From(query.Table("user_relations")).
		Join(
			query.INNER, query.TableAs("users", "relation"),
			query.Eq(query.Field("relation.id"), query.Field("target_user_id")),
		).
		Join(
			query.INNER, query.TableAs("roles", "role"),
			query.Eq(query.Field("role.id"), query.Field("relation.role_id")),
		).
		Where(
			query.Eq(query.Field("source_user_id"), query.Literal(1)),
		).
		End()

	fmt.Println(sqlQuery)

	query, args := sqlQuery.SQLCode()
	rows, err := sqlQuery.DB().Query(query, args...)

	if err != nil {
		panic(err)
	}

	type Result = []any

	var result []Result

	for rows.Next() {
		cols, err := rows.Columns()

		if err != nil {
			panic(err)
		}

		rowsRef := make([]any, len(cols))

		for i := range rowsRef {
			rowsRef[i] = new(any)
		}

		if err := rows.Scan(rowsRef...); err != nil {
			panic(err)
		}

		for i, row := range rowsRef {
			rowsRef[i] = *row.(*any)
		}

		result = append(result, rowsRef)
	}

	fmt.Println(result)
}
