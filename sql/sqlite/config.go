package sqlite

import (
	"errors"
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

type simpleConflictHandler struct {
	*query.InsertClause[Config]
	action string
}

func (s *simpleConflictHandler) InternalSQL() string {
	return "INSERT OR " + s.action + " INTO " + s.GetTable().InternalSQL()
}

type Upsert struct {
	query.BasicClause
	onField []query.Field
	set     []query.Assignment
	filter  *query.BinOpExpr[query.BoolBinop]
}

func (u *Upsert) InternalSQL() string {
	code := u.Prev().InternalSQL() + " ON CONFLICT ("

	for idx, field := range u.onField {
		code += field.InternalSQL()

		if idx != len(u.onField)-1 {
			code += ", "
		}
	}

	code += ") DO UPDATE SET "

	for idx, assignment := range u.set {
		code += assignment.Field.InternalSQL() + " = " + assignment.Value.InternalSQL()

		if idx != len(u.set)-1 {
			code += ", "
		}
	}

	if u.filter == nil {
		return code
	}

	code += " WHERE " + u.filter.InternalSQL()

	return code
}
func (u *Upsert) Values() []any {
	values := u.Prev().Values()

	for _, assignment := range u.set {
		values = append(values, assignment.Value.Values()...)
	}

	if u.filter != nil {
		values = append(values, u.filter.Values()...)
	}

	return values
}

func (u *Upsert) OverConstraintFields(fields ...query.Field) *Upsert {
	u.onField = append(u.onField, fields...)
	return u
}
func (u *Upsert) Set(sets ...query.Assignment) *Upsert {
	u.set = append(u.set, sets...)
	return u
}
func (u *Upsert) FilteredBy(filter query.BinOpExpr[query.BoolBinop]) *Upsert {
	u.filter = &filter
	return u
}

func (u *Upsert) End(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	if len(u.set) == 0 || len(u.onField) == 0 {
		return errors.New("no constraint fields nor setter clause")
	}

	conflictHandler.Upsert = u

	return nil
}

type ConflictHandler struct {
	*simpleConflictHandler
	*Upsert
}

func (h *ConflictHandler) setAction(action string) {
	h.simpleConflictHandler = &simpleConflictHandler{
		action: action,
	}
}

func (h *ConflictHandler) HandleConflict(i query.GenericInsert) error {
	inserter := i.(*query.InsertClause[Config])

	if h.simpleConflictHandler != nil {
		h.simpleConflictHandler.InsertClause = inserter
		inserter.Next().SetPrev(h.simpleConflictHandler)
		return nil
	}

	last := query.Clause(inserter)

	for last.Next() != nil {
		last = last.Next()
	}

	last.SetNext(h.Upsert)
	h.Upsert.SetPrev(last)

	return nil
}

func ResolveByAborting(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.setAction("ABORT")

	return nil
}
func ResolveByRollback(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.setAction("ROLLBACK")

	return nil
}
func ResolveByFailing(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.setAction("FAIL")

	return nil
}
func ResolveByIgnoring(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.setAction("IGNORE")

	return nil
}
func ResolveByReplacing(c query.ConflictHandler) error {
	conflictHandler := c.(*ConflictHandler)

	conflictHandler.setAction("REPLACE")

	return nil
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
