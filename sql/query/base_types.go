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

type RawQuerier[C Config] struct {
	SelectQuerier[C]
}

func NewRawQuery[C Config](db *sql.DB) *RawQuerier[C] {
	return &RawQuerier[C]{SelectQuerier[C]{database: db}}
}

type CloserTypes[C Config] interface {
	*RawQuery[C] | *RawStmt[C]
}

type Closer[C Config, CloserT CloserTypes[C]] interface {
	Prev() State
	Err() error
	SetPrev(prev State)
	DB() *sql.DB
	End() CloserT
}

type closingSQL[C Config, Closing CloserTypes[C]] struct {
	prev State
}

func (c *closingSQL[C, Closing]) End() Closing {
	var (
		closing Closing
		a       any = &closing
	)

	switch closing := a.(type) {
	case **RawQuery[C]:
		prev := c.prev
		var selectClause *SelectQuerier[C]

		for prev != nil && selectClause == nil {
			selectClause, _ = prev.(*SelectQuerier[C])

			prev = prev.Prev()
		}

		if selectClause == nil {
			panic("no select clause found")
		}

		*closing = &RawQuery[C]{
			last:      c.prev,
			returning: selectClause.selections,
		}
	case **RawStmt[C]:
		*closing = &RawStmt[C]{
			last: c.prev,
		}
	default:
		panic("unreachable")
	}

	return closing

}
func (c *closingSQL[C, Cl]) Err() error  { return c.prev.Err() }
func (c *closingSQL[C, Cl]) Prev() State { return c.prev }
func (c *closingSQL[C, Cl]) SetPrev(prev State) {
	c.prev = prev
}
func (c *closingSQL[C, Cl]) DB() *sql.DB {
	return c.prev.DB()
}

type ClosingQuery[C Config] struct {
	closingSQL[C, *RawQuery[C]]
}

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

func (r RawStmt[C]) Returning(expr ...Expr) Closer[C, *RawQuery[C]] {
	ret := &ReturningClause[C]{
		closingSQL: closingSQL[C, *RawQuery[C]]{
			prev: r.last,
		},
		returning: expr,
	}

	return ret
}

func (r RawStmt[C]) SQLCode() (string, []any) {
	return r.config.Placeholder(r.InternalSQL(), r.Values())
}

type ReturningClause[C Config] struct {
	closingSQL[C, *RawQuery[C]]
	returning []Expr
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
