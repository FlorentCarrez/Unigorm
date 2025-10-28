package query

import (
	"database/sql"
	"fmt"
	"strings"
)

const placeholder = "\x01"

type Config interface {
	~struct{}
	Placeholder(query string, args []any) (string, []any)
}

type DefaultConfig struct{}

func (DefaultConfig) Placeholder(query string, args []any) (string, []any) {
	return strings.ReplaceAll(query, placeholder, "?"), args
}

type SQLCode interface {
	SQLCode() (string, []any)
}

type Query interface {
	SQLCode
	DB() *sql.DB
}

// Expr represents all the sql expressions
type Expr interface {
	SQLCode
	Expr() Expr
	IsEarlyExpr() bool
}

type State interface {
	SQLCode
	QueryDB() *sql.DB
	Prev() State
	Err() error
}

type RawQuerier[C Config] struct {
	Select[C]
}

func NewRawQuery[C Config](db *sql.DB) *RawQuerier[C] {
	return &RawQuerier[C]{Select[C]{database: db}}
}

type ClosingQuery[C Config] struct {
	prev State
}

func (c *ClosingQuery[C]) SetPrev(prev State) {
	c.prev = prev
}
func (c *ClosingQuery[C]) QueryDB() *sql.DB {
	return c.prev.QueryDB()
}
func (c *ClosingQuery[C]) End() RawQuery[C] {
	return RawQuery[C]{state: c}
}

type RawQuery[C Config] struct {
	state  *ClosingQuery[C]
	config C
}

func (r RawQuery[C]) DB() *sql.DB {
	return r.state.QueryDB()
}

func (r RawQuery[C]) SQLCode() (string, []any) {
	code, values := r.state.prev.SQLCode()

	return r.config.Placeholder(code, values)
}

func (r RawQuery[C]) String() string {
	code, values := r.state.prev.SQLCode()

	for _, v := range values {
		code = strings.Replace(code, placeholder, fmt.Sprint(v), 1)
	}

	return code
}
