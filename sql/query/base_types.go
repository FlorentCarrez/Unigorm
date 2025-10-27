package query

import "database/sql"

// Expr represents all the sql expressions
type Expr interface {
	SQLString() string
	Expr() Expr
	IsEarlyExpr() bool
}

type State interface {
	DB() *sql.DB
	Prev() State
	Err() error
	SQLString() string
}

type RawQuerier struct {
	Select
	db *sql.DB
}
