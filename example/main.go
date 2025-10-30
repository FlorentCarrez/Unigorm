package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"github.com/DarkMiMolle/Unigorm/sql/query"
	"github.com/DarkMiMolle/Unigorm/sql/sqlite"
)

func main() {
	db, err := sql.Open("sqlite3", "example/example1.sqlite")

	if err != nil {
		panic(err)
	}

	rawBuilder := query.NewRawBuilder[sqlite.Config](db)

	sqlQuery := rawBuilder.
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
		Limit(1).
		End()

	fmt.Println(sqlQuery)

	result, err := sqlQuery.Run()

	fmt.Println(result, err)

	insertStmt := rawBuilder.
		InsertInto(query.Table("users"), []query.Field{"name", "email", "role_id"}).
		OnConflict(sqlite.ResolveByRollback).
		With([]query.Expr{query.Literal("Camille2"), query.Literal("camille@example.com"), query.Literal(1)}).
		End()

	fmt.Println(insertStmt)
	fmt.Println(insertStmt.SQLCode())

	sqlQuery = insertStmt.Returning(query.Field("name"), query.Field("email"))

	fmt.Println(sqlQuery.SQLCode())

	result, err = sqlQuery.Run()

	fmt.Println(result, err)
}
