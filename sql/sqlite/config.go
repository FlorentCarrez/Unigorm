package sqlite

import (
	"strings"

	"github.com/DarkMiMolle/Unigorm/sql/query"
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

type ConflictHandler struct {
	*query.InsertClause[Config]
	action string
}

func (h *ConflictHandler) InternalSQL() string {
	return "INSERT OR " + h.action + " INTO " + h.GetTable().InternalSQL()
}

func (h *ConflictHandler) HandleConflict(i query.GenericInsert) error {
	inserter := i.(*query.InsertClause[Config])

	h.InsertClause = inserter
	inserter.Next().SetPrev(h)

	return nil
}

func ResolveByAborting(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.action = "ABORT"

	return nil
}
func ResolveByRollback(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.action = "ROLLBACK"

	return nil
}
func ResolveByFailing(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.action = "FAIL"

	return nil
}
func ResolveByIgnoring(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.action = "IGNORE"

	return nil
}
func ResolveByReplacing(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.action = "REPLACE"

	return nil
}

func (Config) NewConflictHandlerOld() query.Clause {
	return &ConflictHandler{}
}
func (Config) NewConflictHandler() query.ConflictHandler {
	return &ConflictHandler{}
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

const Distinct = query.BoolBinop("IS DISTINCT FROM")

func IsDistinct(f query.Field, from query.Expr) query.BinOpExpr[query.BoolBinop] {
	return query.BinOpExpr[query.BoolBinop]{
		Left:     f,
		Right:    from,
		Operator: Distinct,
	}
}
