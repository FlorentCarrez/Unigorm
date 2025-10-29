package query

import (
	"database/sql"
	"fmt"
	"strings"
)

type RawBuilder[C Config] struct {
	Selecter[C]
}

func NewRawBuilder[C Config](db *sql.DB) *RawBuilder[C] {
	return &RawBuilder[C]{Selecter[C]{db: db}}
}

type RawQuery[C Config] struct {
	last      State
	returning []Expr
	config    C
}

func (r RawQuery[C]) DB() *sql.DB {
	return r.last.DB()
}

func (r RawQuery[C]) InternalSQL() string {
	return r.last.InternalSQL()
}

func (r RawQuery[C]) Values() []any {
	return r.last.Values()
}

func (r RawQuery[C]) String() string {
	code := r.InternalSQL()

	for _, v := range r.Values() {
		code = strings.Replace(code, Placeholder, fmt.Sprint(v), 1)
	}

	return code
}

func (r RawQuery[C]) SQLCode() (string, []any) {
	return r.config.Placeholder(r.InternalSQL(), r.Values())
}

func (r RawQuery[C]) Run() ([]map[string]any, error) {
	code, values := r.SQLCode()
	rows, err := r.DB().Query(code, values...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []map[string]any

	for rows.Next() {
		cols := r.returning
		rowsRef := make([]any, len(cols))

		for i := range rowsRef {
			rowsRef[i] = new(any)
		}

		if err := rows.Scan(rowsRef...); err != nil {
			return nil, err
		}

		result := make(map[string]any, len(cols))

		for i, col := range cols {
			result[Stringify(col)] = *rowsRef[i].(*any)
		}

		results = append(results, result)
	}

	return results, nil
}

// ------- stmt

type RawStmt[C Config] struct {
	last   State
	config C
}

func (r RawStmt[C]) DB() *sql.DB {
	return r.last.DB()
}

func (r RawStmt[C]) InternalSQL() string {
	return r.last.InternalSQL()
}

func (r RawStmt[C]) Values() []any {
	return r.last.Values()
}

func (r RawStmt[C]) String() string {
	panic("not implemented")
}

func (r RawStmt[C]) SQLCode() (string, []any) {
	return r.config.Placeholder(r.InternalSQL(), r.Values())
}

func (r RawStmt[C]) Run() (sql.Result, error) {
	return r.DB().Exec(r.InternalSQL(), r.Values()...)
}

type ReturningRawStmt[C Config] struct {
	RawStmt[C]
}

func (r ReturningRawStmt[C]) Returning(expr ...Expr) Closer[C, *RawQuery[C]] {
	ret := &ReturningClause[C]{
		closingSQL: closingSQL[C, *RawQuery[C]]{
			prev: r.last,
		},
		returning: expr,
	}

	return ret
}

type ReturningClause[C Config] struct {
	closingSQL[C, *RawQuery[C]]
	returning []Expr
}
