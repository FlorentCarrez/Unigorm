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

type Query interface {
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

type RawQuerier[C Config] struct {
	SelectQuerier[C]
}

func NewRawQuery[C Config](db *sql.DB) *RawQuerier[C] {
	return &RawQuerier[C]{SelectQuerier[C]{database: db}}
}

type ClosingQuery[C Config] struct {
	prev State
}

func (c *ClosingQuery[C]) Prev() State { return c.prev }
func (c *ClosingQuery[C]) SetPrev(prev State) {
	c.prev = prev
}
func (c *ClosingQuery[C]) DB() *sql.DB {
	return c.prev.DB()
}
func (c *ClosingQuery[C]) End() RawQuery[C] {
	return RawQuery[C]{state: c}
}

type RawQuery[C Config] struct {
	state  *ClosingQuery[C]
	config C
}

func (r RawQuery[C]) DB() *sql.DB {
	return r.state.DB()
}

func (r RawQuery[C]) InternalSQL() string {
	return r.state.prev.InternalSQL()
}

func (r RawQuery[C]) Values() []any {
	return r.state.prev.Values()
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
