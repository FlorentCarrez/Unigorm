package query

import (
	"database/sql"
	"fmt"
	"strings"
)

const Placeholder = "\x00"

type Config interface {
	~struct{}
	Placeholder(query string, args []any) (string, []any)
}

type DefaultConfig struct{}

func (DefaultConfig) Placeholder(query string, args []any) (string, []any) {
	return strings.ReplaceAll(query, Placeholder, "?"), args
}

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
	SQLCode() (string, []any)
	DB() *sql.DB
}

// Expr represents all the sql expressions
type Expr interface {
	SQLElement
	Expr() Expr
	IsEarlyExpr() bool
}

type State interface {
	SQLElement
	DB() *sql.DB
	Prev() State
	Err() error
}
