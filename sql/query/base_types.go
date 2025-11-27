package query

import (
	"errors"
	"fmt"
	"github.com/jmoiron/sqlx"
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
	DB() *sqlx.DB
}

// Expr represents all the sql expressions
type Expr interface {
	SQLElement
	Expr() Expr
	IsEarlyExpr() bool
}

type Clause interface {
	SQLElement
	DB() *sqlx.DB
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
