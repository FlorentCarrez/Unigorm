package query

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type SQLElement interface {
	InternalSQL() string
	Values() []any
}

func Stringify(elem SQLElement) string {
	str := elem.InternalSQL()

	for _, val := range elem.Values() {
		str = strings.Replace(str, Placeholder, fmt.Sprint(val), 1)
	}

	return str
}

type SQLCode interface {
	SQLElement
	SQLCode() (string, []any, error)
	DB() *sql.DB
}

// Expr represents all the sql expressions
type Expr interface {
	SQLElement
	Expr() Expr
	IsEarlyExpr() bool
}

type Clause interface {
	SQLElement
	DB() *sql.DB
	Prev() Clause
	Next() Clause
	SetPrev(prev Clause)
	SetNext(next Clause)
	Err() error
}

type errorClause[C Clause] struct {
	Clause
	msg string
}

func (e errorClause[C]) Err() error {
	return errors.New(e.msg)
}

func Values(exprs ...any) []Expr {
	values := make([]Expr, len(exprs))

	for i, expr := range exprs {
		switch v := expr.(type) {
		case Expr:
			values[i] = v
		default:
			values[i] = Literal(v)
		}
	}

	return values
}
