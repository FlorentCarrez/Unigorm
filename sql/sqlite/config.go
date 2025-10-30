package sqlite

import (
	"errors"
	"github.com/DarkMiMolle/Unigorm/sql/query"
	"strings"
)

type Config struct{}

func (Config) Placeholder(q string, args []any) (string, []any) {
	return strings.ReplaceAll(q, query.Placeholder, "?"), args
}

type pagination struct {
	limit  *int
	offset *int
}

func (p *pagination) InternalSQL() string {
	var code string

	if p.limit != nil {
		code += " LIMIT " + query.Placeholder
	}

	if p.offset != nil {
		code += " OFFSET " + query.Placeholder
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

func (Config) Pagination() query.Pagination {
	return &pagination{}
}

func (Config) HandleConflict(i query.GenericInsert) error {
	if i == nil {
		return errors.New("inserter is nil")
	}

	inserter, ok := i.(*query.InsertClause[Config])

	if !ok {
		return errors.New("inserter is not an InsertClause compatible with that config")
	}

	if inserter.Prev() != nil {
		return errors.New("conflict can only appear on INSERT clause (so it can't have a previous clause)")
	}

	if inserter.GetConflictHandler() == nil {
		return nil // we do nothing
	}

	inserter.GetConflictHandler().(*DefaultConflictHandler).handle(inserter)

	return nil
}

type DefaultConflictHandler struct {
	*query.InsertClause[Config]
	action string
}

func (d DefaultConflictHandler) InternalSQL() string {
	return "INSERT OR " + d.action + " INTO " + d.GetTable().InternalSQL()
}

func (d DefaultConflictHandler) Abort() (DefaultConflictHandler, error) {
	d.action = "ABORT"
	return d, nil
}
func (d DefaultConflictHandler) Rollback() (DefaultConflictHandler, error) {
	d.action = "ROLLBACK"
	return d, nil
}
func (d DefaultConflictHandler) Fail() (DefaultConflictHandler, error) {
	d.action = "FAIL"
	return d, nil
}
func (d DefaultConflictHandler) Ignore() (DefaultConflictHandler, error) {
	d.action = "IGNORE"
	return d, nil
}
func (d DefaultConflictHandler) Replace() (DefaultConflictHandler, error) {
	d.action = "REPLACE"
	return d, nil
}

func (d *DefaultConflictHandler) handle(inserter *query.InsertClause[Config]) {
	d.InsertClause = inserter
	inserter.Next().SetPrev(d)
}

func (Config) NewConflictHandler() query.Clause {
	return &DefaultConflictHandler{}
}

type returningClause[C query.Config] struct {
	query.ClosingSQL[C, *query.RawQuery[C]]
	returning []query.Expr
}

func (r *returningClause[C]) InternalSQL() string {
	code := r.Prev().InternalSQL()

	if len(r.returning) == 0 {
		return code
	}

	code += " RETURNING "

	for idx, val := range r.returning {
		code += val.InternalSQL()

		if idx < len(r.returning)-1 {
			code += ","
		}
	}

	return code
}
func (r *returningClause[C]) Values() []any {
	values := r.Prev().Values()

	for _, val := range r.returning {
		values = append(values, val.Values()...)
	}

	return values
}

func (r *returningClause[C]) SetReturning(expr ...query.Expr) {
	r.returning = expr
}

func (r *returningClause[C]) GetReturnedValues() []query.Expr {
	return r.returning
}

func (Config) Returning() query.Returning {
	return &returningClause[Config]{}
}
