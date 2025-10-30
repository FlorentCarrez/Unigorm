package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type Selecter[C Config] = SelectClause[C, *RawQuery[C]]

type SelectClause[C Config, CL CloserTypes[C]] struct {
	BasicClause
	db         *sql.DB
	distinct   bool
	selections []Expr
}

func (s *SelectClause[C, CL]) GetReturnedValues() []Expr {
	return s.selections
}

func (s *SelectClause[C, CL]) DB() *sql.DB {
	if s.db != nil {
		return s.db
	}

	return s.prev.DB()
}

func (s *SelectClause[C, CL]) InternalSQL() string {
	code := "SELECT "

	if s.prev != nil {
		code = s.prev.InternalSQL() + " " + code
	}

	for i, selection := range s.selections {
		code += selection.InternalSQL()

		if i < len(s.selections)-1 {
			code += ", "
		}
	}

	return code
}
func (s *SelectClause[C, CL]) Values() []any {
	var values []any

	for _, selection := range s.selections {
		values = append(values, selection.Values()...)
	}

	return values
}

func (s *SelectClause[C, CL]) Select(selections ...Expr) *FromClause[C, CL] {
	s.selections = append(s.selections, selections...)
	return newState[FromClause[C, CL]](s)
}

func (s *SelectClause[C, CL]) SelectDistinct(selections ...Expr) *FromClause[C, CL] {
	s.distinct = true
	return s.Select(selections...)
}

type FromClause[C Config, CL CloserTypes[C]] struct {
	BasicClause
	next Clause
	from DataSource
}

func (f *FromClause[C, CL]) InternalSQL() string {
	return f.prev.InternalSQL() + " FROM " + f.from.InternalSQL()
}

func (f *FromClause[C, CL]) Values() []any {
	return append(f.from.Values(), f.from.Values()...)
}

func (f *FromClause[C, CL]) From(source DataSource) *JoinsClause[C, CL] {
	f.from = source
	return newState[JoinsClause[C, CL]](f)
}

type JoinKind string

const (
	INNER JoinKind = "INNER"
	LEFT  JoinKind = "LEFT"
	RIGHT JoinKind = "RIGHT"
	FULL  JoinKind = "FULL"
	CROSS JoinKind = "CROSS"
)

type Join[C Config, CL CloserTypes[C]] struct {
	kind   JoinKind
	source DataSource
	on     BinOpExpr[BoolBinop] // must be EarlyExpr
}

func (j Join[C, CL]) InternalSQL() string {
	return fmt.Sprintf(
		"%s JOIN %s ON %s",
		j.kind, j.source.InternalSQL(), j.on.InternalSQL(),
	)
}

func (j Join[C, CL]) Values() []any {
	return append(j.source.Values(), j.on.Values()...)
}

type JoinsClause[C Config, CL CloserTypes[C]] struct {
	WhereClause[C, CL] // JoinsClause are optional, so it can be a WhereClause instead
	from               Clause
	joins              []Join[C, CL]
}

func (j *JoinsClause[C, CL]) Prev() Clause {
	return j.from
}

func (j *JoinsClause[C, CL]) SetPrev(prev Clause) {
	j.from = prev
	j.WhereClause.SetPrev(prev)
}

func (j *JoinsClause[C, CL]) DB() *sql.DB { return j.Prev().DB() }

func (j *JoinsClause[C, CL]) Err() error {
	err := j.Prev().Err()

	for i, join := range j.joins {
		if !join.on.IsEarlyExpr() {
			err = errors.Join(
				err,
				fmt.Errorf(
					"join n°%v: '%s', ON clause should be early expr (ON EarlyExpr)",
					i, join.InternalSQL(),
				),
			)
		}
	}

	return err
}

func (j *JoinsClause[C, CL]) InternalSQL() string {
	var prevStr string

	if j.from != nil {
		prevStr = j.from.InternalSQL()
	} else {
		prevStr = j.prev.InternalSQL()
	}

	for _, join := range j.joins {
		prevStr += " " + join.InternalSQL()
	}

	return prevStr
}

func (j *JoinsClause[C, CL]) Values() []any {
	values := j.Prev().Values()

	for _, join := range j.joins {
		values = append(values, join.Values()...)
	}

	return values
}

func (j *JoinsClause[C, CL]) Join(joinKind JoinKind, source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause[C, CL] {
	j.joins = append(j.joins, Join[C, CL]{kind: joinKind, source: source, on: on})

	j.WhereClause.SetPrev(j)

	return j
}
func (j *JoinsClause[C, CL]) DefaultJoin(source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause[C, CL] {
	return j.Join(INNER, source, on)
}

type WhereClause[C Config, CL CloserTypes[C]] struct {
	GroupByClause[C, CL]
	prev      Clause
	condition BinOpExpr[BoolBinop] // condition must be EarlyExpr
}

func (w *WhereClause[C, CL]) Prev() Clause {
	return w.prev
}

func (w *WhereClause[C, CL]) SetPrev(prev Clause) {
	w.prev = prev
	w.GroupByClause.SetPrev(prev)
}

func (w *WhereClause[C, CL]) DB() *sql.DB { return w.Prev().DB() }

func (w *WhereClause[C, CL]) Err() error {
	if !w.condition.IsEarlyExpr() {
		return errors.Join(
			w.Prev().Err(),
			errors.New("where condition should be early expr (WHERE EarlyExpr)"),
		)
	}

	return nil
}

func (w *WhereClause[C, CL]) InternalSQL() string {
	prevStr := w.prev.InternalSQL()

	return fmt.Sprintf("%s WHERE %s", prevStr, w.condition.InternalSQL())
}

func (w *WhereClause[C, CL]) Where(condition BinOpExpr[BoolBinop], and ...BinOpExpr[BoolBinop]) *WhereClause2[C, CL] {
	w.GroupByClause.SetPrev(w)
	w.condition = condition

	for _, cond := range and {
		w.condition = And(w.condition, cond)
	}

	return (*WhereClause2[C, CL])(w)
}

func (w *WhereClause[C, CL]) Values() []any {
	return append(w.Prev().Values(), w.condition.Values()...)
}

type WhereClause2[C Config, CL CloserTypes[C]] WhereClause[C, CL]

func (w *WhereClause2[C, CL]) Prev() Clause {
	return w.prev
}

func (w *WhereClause2[C, CL]) Err() error {
	return (*WhereClause[C, CL])(w).Err()
}

func (w *WhereClause2[C, CL]) InternalSQL() string {
	return (*WhereClause[C, CL])(w).InternalSQL()
}
func (w *WhereClause2[C, CL]) Values() []any {
	return (*WhereClause[C, CL])(w).Values()
}

func (w *WhereClause2[C, CL]) Or(condition BinOpExpr[BoolBinop], and ...BinOpExpr[BoolBinop]) *WhereClause2[C, CL] {
	w.condition = Or(w.condition, condition)

	for _, cond := range and {
		w.condition = And(w.condition, cond)
	}

	return w
}

type GroupByClause[C Config, CL CloserTypes[C]] struct {
	HavingClause[C, CL]
	exprs []Expr // all expr must me EarlyExpr
}

func (g *GroupByClause[C, CL]) Err() error {
	err := g.Prev().Err()

	for i, expr := range g.exprs {
		if !expr.IsEarlyExpr() {
			err = errors.Join(
				err,
				fmt.Errorf(
					"expr n°%v: '%s' should be early expr (GROUP BY EarlyExpr)",
					i, expr.InternalSQL(),
				),
			)
		}
	}

	return err
}

func (g *GroupByClause[C, CL]) InternalSQL() string {
	code := g.prev.InternalSQL() + " GROUP BY "

	for i, field := range g.exprs {
		code += field.InternalSQL()

		if i < len(g.exprs)-1 {
			code += ", "
		}
	}

	return code
}

func (g *GroupByClause[C, CL]) Values() []any {
	values := g.prev.Values()

	for _, expr := range g.exprs {
		values = append(values, expr.Values()...)
	}

	return values
}

func (g *GroupByClause[C, CL]) GroupBy(exprs ...Expr) *HavingClause[C, CL] {
	g.exprs = exprs
	return newState[HavingClause[C, CL]](g)
}

type HavingClause[C Config, CL CloserTypes[C]] struct {
	OrderByClause[C, CL]
	condition BinOpExpr[BoolBinop]
}

func (h *HavingClause[C, CL]) InternalSQL() string {
	prevStr := h.prev.InternalSQL()

	return fmt.Sprintf("%s HAVING %v", prevStr, h.condition.InternalSQL())
}

func (h *HavingClause[C, CL]) Values() []any {
	return append(h.prev.Values(), h.condition.Values()...)
}

func (h *HavingClause[C, CL]) Having(condition BinOpExpr[BoolBinop]) *OrderByClause[C, CL] {
	h.condition = condition
	return newState[OrderByClause[C, CL]](h)
}

type orderExpr struct {
	expr Expr
	dir  string
}

type OrderByClause[C Config, CL CloserTypes[C]] struct {
	Pager[C, CL]
	orders []orderExpr
}

func (o *OrderByClause[C, CL]) InternalSQL() string {
	prevStr := o.prev.InternalSQL()

	sqlString := prevStr + " ORDER BY "

	for i, order := range o.orders {
		sqlString += order.expr.InternalSQL() + " " + order.dir
		if i < len(o.orders)-1 {
			sqlString += ", "
		}
	}

	return sqlString
}

func (o *OrderByClause[C, CL]) Values() []any {
	values := o.prev.Values()

	for _, order := range o.orders {
		values = append(values, order.expr.Values()...)
	}

	return values
}

func (o *OrderByClause[C, CL]) OrderBy(order ...orderExpr) *Pager[C, CL] {
	o.orders = order
	return newState[Pager[C, CL]](o)
}

type Pager[C Config, CL CloserTypes[C]] struct {
	closingSQL[C, CL]
	pagination Pagination
}

func (p *Pager[C, CL]) SelfInit() {
	var config C
	p.pagination = config.Pagination()
}

func (p *Pager[C, CL]) InternalSQL() string { return p.prev.InternalSQL() + p.pagination.InternalSQL() }

func (p *Pager[C, CL]) Values() []any {
	return append(p.prev.Values(), p.pagination.Values()...)
}

func (p *Pager[C, CL]) Limit(limit int) Closer[C, CL] {
	p.pagination.SetLimit(limit)

	return newClosingSQL[C, CL](p)
}

func (p *Pager[C, CL]) Offset(offset int) Closer[C, CL] {
	p.pagination.SetOffset(offset)
	return newClosingSQL[C, CL](p)
}

func (p *Pager[C, CL]) Page(offset int, limit int) Closer[C, CL] {
	p.pagination.SetOffset(offset)
	p.pagination.SetLimit(limit)

	return newClosingSQL[C, CL](p)
}

type ClosingQuery[C Config] = closingSQL[C, *RawQuery[C]]

func newState[
	C any,
	PtrC interface {
		*C
		Clause
		SetPrev(Clause)
	},
	P interface {
		Clause
		SetNext(Clause)
	},
](prev P) PtrC {
	var clause PtrC = new(C)

	if init, ok := Clause(clause).(interface{ SelfInit() }); ok {
		init.SelfInit()
	}

	if p, ok := Clause(prev).(interface{ setNext(PtrC) }); ok {
		p.setNext(clause)
	} else {
		prev.SetNext(clause)
	}

	if c, ok := Clause(clause).(interface{ setPrev(P) }); ok {
		c.setPrev(prev)
	} else {
		clause.SetPrev(prev)
	}

	return clause
}
