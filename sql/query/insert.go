package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type Inserter[C Config] = InsertClause[C]

type InsertClause[C Config] struct {
	db    *sql.DB
	prev  State // foreshadowing the needs for the Update clause
	table TableSource
	cols  []Field
}

func (i *InsertClause[C]) InternalSQL() string {
	code := "INSERT INTO " + i.table.InternalSQL() + " ("

	for idx, col := range i.cols {
		code += col.InternalSQL()

		if idx < len(i.cols)-1 {
			code += ","
		}
	}

	return code + ")"
}
func (i *InsertClause[C]) Values() []any { return nil }

func (i *InsertClause[C]) DB() *sql.DB { return i.db }
func (i *InsertClause[C]) Prev() State { return nil }
func (i *InsertClause[C]) Err() error  { return nil }

func (i *InsertClause[C]) InsertInto(table TableSource, cols []Field) *InsertValues[C] {
	i.table = table
	i.cols = cols

	return &InsertValues[C]{inserter: i}
}

type InsertValues[C Config] struct {
	inserter *InsertClause[C]
	isSelect bool
	values   []Expr // must be early expr
}

func (i *InsertValues[C]) InternalSQL() string {
	code := i.Prev().InternalSQL()

	if i.isSelect {
		return code
	}
	code += " VALUES ("

	for idx, val := range i.values {
		code += val.InternalSQL()

		if idx < len(i.values)-1 {
			code += ","
		}
	}

	return code + ")"
}

func (i *InsertValues[C]) Values() []any {
	values := i.Prev().Values()

	if i.isSelect {
		return values
	}

	for _, val := range i.values {
		values = append(values, val.Values()...)
	}

	return values
}

func (i *InsertValues[C]) DB() *sql.DB { return i.inserter.DB() }

func (i *InsertValues[C]) Prev() State { return i.inserter }

func (i *InsertValues[C]) Err() error {
	if i.isSelect {
		return i.Prev().Err()
	}

	err := i.Prev().Err()

	for idx, val := range i.values {
		if !val.IsEarlyExpr() {
			err = errors.Join(
				err,
				fmt.Errorf(
					"values should be early expr (value n°%v: '%s')",
					idx, val.InternalSQL(),
				),
			)
		}
	}

	return err
}

func (i *InsertValues[C]) With(values ...Expr) {
	i.values = values
}

func (i *InsertValues[C]) selectClause() *SelectClause[C, *RawStmt[C]] {
	i.isSelect = true
	return &SelectClause[C, *RawStmt[C]]{
		prev: i.Prev(),
		db:   i.DB(),
	}
}

func (i *InsertValues[C]) Select(field ...Expr) *FromClause[C, *RawStmt[C]] {
	return i.selectClause().Select(field...)
}

func (i *InsertValues[C]) SelectDistinct(field ...Expr) *FromClause[C, *RawStmt[C]] {
	return i.selectClause().SelectDistinct(field...)
}
