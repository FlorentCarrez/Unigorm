package query

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const Placeholder = "\x00"

type Pagination interface {
	SQLElement
	SetLimit(limit int)
	SetOffset(offset int)
	Limit() *int
	Offset() *int
}

type pagination struct {
	limit  *int
	offset *int
}

func (p *pagination) InternalSQL() string {
	var code string

	if p.limit != nil {
		code += " LIMIT " + Placeholder
	}

	if p.offset != nil {
		code += " OFFSET " + Placeholder
	}

	return code
}
func (p *pagination) Values() []any {
	var values []any

	if p.limit != nil {
		values = append(values, *p.limit)
	}

	if p.offset != nil {
		values = append(values, *p.offset)
	}

	return values
}

func (p *pagination) SetLimit(limit int) {
	p.limit = &limit
}
func (p *pagination) SetOffset(offset int) {
	p.offset = &offset
}
func (p *pagination) Limit() *int {
	return p.limit
}
func (p *pagination) Offset() *int {
	return p.offset
}

type Returning interface {
	Clause
	SetPrev(prev Clause)
	SetReturning(expr ...Expr)
}

type ConfigMethods interface {
	Placeholder(query string, args []any) (string, []any)
	Pagination() Pagination
	HandleConflict(inserter GenericInsert) error
	NewConflictHandler() Clause
	Returning() Returning
}

type Config interface {
	~struct{}
	ConfigMethods
}

type DefaultConfig struct{}

func (DefaultConfig) Placeholder(query string, args []any) (string, []any) {
	return strings.ReplaceAll(query, Placeholder, "?"), args
}

func (DefaultConfig) Pagination() Pagination {
	return &pagination{}
}

func (DefaultConfig) HandleConflict(i GenericInsert) error {
	if i == nil {
		return errors.New("inserter is nil")
	}

	inserter, ok := i.(*InsertClause[DefaultConfig])

	if !ok {
		return errors.New("inserter is not an InsertClause compatible with that config")
	}

	if inserter.Prev() != nil {
		return errors.New("conflict can only appear on INSERT clause (so it can't have a previous clause)")
	}

	if inserter.conflictHandler == nil {
		return nil // we do nothing
	}

	inserter.conflictHandler.(*DefaultConflictHandler).handle(inserter)

	return nil
}

func (DefaultConfig) NewConflictHandler() Clause {
	return &DefaultConflictHandler{}
}

func (DefaultConfig) Returning() Returning {
	return &returningClause[DefaultConfig]{}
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
