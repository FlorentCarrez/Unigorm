package main

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"

	_ "github.com/mattn/go-sqlite3"

	"github.com/DarkMiMolle/Unigorm/sql/query"
	"github.com/DarkMiMolle/Unigorm/sql/sqlite"
)

func main() {
	db, err := sqlx.Open("sqlite3", "example/example1.sqlite")

	if err != nil {
		panic(err)
	}

	rawBuilder := query.NewRawBuilder[sqlite.Config](db)

	sqlQuery := rawBuilder.Selecter.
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

	result, err := sqlQuery.Run(context.TODO())

	fmt.Println(result, err)

	insertStmt := rawBuilder.Inserter.
		InsertInto(query.Table("users"), []query.Field{"name", "email", "role_id"}).
		OnConflict(new(sqlite.Upsert).
			OverConstraintFields("email").
			Set(
				query.Assignment{Field: "name", Value: query.Field("excluded.name")},
				query.Assignment{Field: "email", Value: query.Field("excluded.email")},
			).End,
		).
		With(
			query.Values("Camille2", "camille@example.com", 1),
			query.Values("florent3", "florent@email.com", 3),
		).
		End()

	fmt.Println(insertStmt)
	fmt.Println(insertStmt.SQLCode())

	sqlQuery = insertStmt.Returning(query.Field("name"), query.Field("email"))

	fmt.Println(sqlQuery.SQLCode())

	result, err = sqlQuery.Run(context.TODO())

	fmt.Println(result, err)

	updateStmt := rawBuilder.Updater.
		Update(query.Table("users")).
		Set("name", query.Literal("Camille")).
		Where(query.Eq(query.Field("name"), query.Literal("Camille2"))).
		End().Returning(query.Field("name"), query.Field("email"))

	fmt.Println(updateStmt)
	fmt.Println(updateStmt.SQLCode())

	result, err = updateStmt.Run(context.TODO())

	fmt.Println(result, err)

}
