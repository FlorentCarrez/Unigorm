package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type SelectQuerier[C Config] struct {
	database   *sql.DB
	distinct   bool
	selections []Expr
}

func (s *SelectQuerier[C]) Select(selections ...Expr) *FromClause[C] {
	s.selections = append(s.selections, selections...)
	return &FromClause[C]{prev: s}
}

func (s *SelectQuerier[C]) SelectDistinct(selections ...Expr) *FromClause[C] {
	s.distinct = true
	return s.Select(selections...)
}

func (s *SelectQuerier[C]) DB() *sql.DB  { return s.database }
func (*SelectQuerier[C]) Prev() State    { return nil }
func (s *SelectQuerier[C]) First() State { return s }
func (*SelectQuerier[C]) Err() error     { return nil }

func (s *SelectQuerier[C]) InternalSQL() string {
	sqlString := "SELECT "

	for i, selection := range s.selections {
		sqlString += selection.InternalSQL()

		if i < len(s.selections)-1 {
			sqlString += ", "
		}
	}

	return sqlString
}
func (s *SelectQuerier[C]) Values() []any {
	var values []any

	for _, selection := range s.selections {
		values = append(values, selection.Values()...)
	}

	return values
}

type FromClause[C Config] struct {
	prev *SelectQuerier[C]
	from DataSource
}

func (f *FromClause[C]) First() State {
	return f.prev.First()
}

func (f *FromClause[C]) Prev() State {
	return f.prev
}

func (f *FromClause[C]) DB() *sql.DB {
	return f.prev.DB()
}

func (f *FromClause[C]) Err() error { return nil }

func (f *FromClause[C]) InternalSQL() string {
	return f.prev.InternalSQL() + " FROM " + f.from.InternalSQL()
}

func (f *FromClause[C]) Values() []any {
	return append(f.from.Values(), f.from.Values()...)
}

func (f *FromClause[C]) From(source DataSource) *JoinsClause[C] {
	f.from = source

	return newState[JoinsClause[C]](f)
}

type JoinKind string

const (
	INNER JoinKind = "INNER"
	LEFT  JoinKind = "LEFT"
	RIGHT JoinKind = "RIGHT"
	FULL  JoinKind = "FULL"
	CROSS JoinKind = "CROSS"
)

type Join[C Config] struct {
	kind   JoinKind
	source DataSource
	on     BinOpExpr[BoolBinop] // must be EarlyExpr
}

func (j Join[C]) InternalSQL() string {
	return fmt.Sprintf(
		"%s JOIN %s ON %s",
		j.kind, j.source.InternalSQL(), j.on.InternalSQL(),
	)
}

func (j Join[C]) Values() []any {
	return append(j.source.Values(), j.on.Values()...)
}

type JoinsClause[C Config] struct {
	WhereClause[C] // JoinsClause are optional, so it can be a WhereClause instead
	from           State
	joins          []Join[C]
}

func (j *JoinsClause[C]) SetPrev(prev State) {
	j.from = prev
	j.WhereClause.SetPrev(prev)
}

func (j *JoinsClause[C]) DB() *sql.DB {
	return j.from.DB()
}

func (j *JoinsClause[C]) Prev() State {
	return j.from
}

func (j *JoinsClause[C]) Err() error {
	var err error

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

func (j *JoinsClause[C]) InternalSQL() string {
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

func (j *JoinsClause[C]) Values() []any {
	values := j.Prev().Values()

	for _, join := range j.joins {
		values = append(values, join.Values()...)
	}

	return values
}

func (j *JoinsClause[C]) Join(joinKind JoinKind, source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause[C] {
	j.joins = append(j.joins, Join[C]{kind: joinKind, source: source, on: on})

	j.WhereClause.SetPrev(j)

	return j
}
func (j *JoinsClause[C]) DefaultJoin(source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause[C] {
	return j.Join(INNER, source, on)
}

type WhereClause[C Config] struct {
	GroupByClause[C]
	prev      State
	condition BinOpExpr[BoolBinop] // condition must be EarlyExpr
}

func (w *WhereClause[C]) Prev() State {
	return w.prev
}

func (w *WhereClause[C]) Err() error {
	if !w.condition.IsEarlyExpr() {
		return errors.New("where condition should be early expr (WHERE EarlyExpr)")
	}

	return nil
}

func (w *WhereClause[C]) InternalSQL() string {
	prevStr := w.prev.InternalSQL()

	return fmt.Sprintf("%s WHERE %s", prevStr, w.condition.InternalSQL())
}

func (w *WhereClause[C]) Where(condition BinOpExpr[BoolBinop], and ...BinOpExpr[BoolBinop]) *WhereClause2[C] {
	w.GroupByClause.prev = w
	w.condition = condition

	for _, cond := range and {
		w.condition = And(w.condition, cond)
	}

	return (*WhereClause2[C])(w)
}

func (w *WhereClause[C]) Values() []any {
	return append(w.Prev().Values(), w.condition.Values()...)
}

func (w *WhereClause[C]) SetPrev(prev State) {
	w.prev = prev
	w.GroupByClause.SetPrev(prev)
}

func (w *WhereClause[C]) DB() *sql.DB {
	return w.prev.DB()
}

type WhereClause2[C Config] WhereClause[C]

func (w *WhereClause2[C]) Prev() State {
	return w.prev
}

func (w *WhereClause2[C]) Err() error {
	return (*WhereClause[C])(w).Err()
}

func (w *WhereClause2[C]) InternalSQL() string {
	return (*WhereClause[C])(w).InternalSQL()
}
func (w *WhereClause2[C]) Values() []any {
	return (*WhereClause[C])(w).Values()
}

func (w *WhereClause2[C]) Or(condition BinOpExpr[BoolBinop], and ...BinOpExpr[BoolBinop]) *WhereClause2[C] {
	w.condition = Or(w.condition, condition)

	for _, cond := range and {
		w.condition = And(w.condition, cond)
	}

	return w
}

type GroupByClause[C Config] struct {
	HavingClause[C]
	exprs []Expr // all expr must me EarlyExpr
}

func (g *GroupByClause[C]) Prev() State {
	return g.prev
}

func (g *GroupByClause[C]) Err() error {
	var err error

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

func (g *GroupByClause[C]) InternalSQL() string {
	code := g.prev.InternalSQL() + " GROUP BY "

	for i, field := range g.exprs {
		code += field.InternalSQL()

		if i < len(g.exprs)-1 {
			code += ", "
		}
	}

	return code
}

func (g *GroupByClause[C]) Values() []any {
	values := g.prev.Values()

	for _, expr := range g.exprs {
		values = append(values, expr.Values()...)
	}

	return values
}

func (g *GroupByClause[C]) GroupBy(exprs ...Expr) *HavingClause[C] {
	g.exprs = exprs
	return newState[HavingClause[C]](g)
}

type HavingClause[C Config] struct {
	OrderByClause[C]
	condition BinOpExpr[BoolBinop]
}

func (h *HavingClause[C]) Prev() State { return h.prev }

func (h *HavingClause[C]) Err() error { return nil }

func (h *HavingClause[C]) InternalSQL() string {
	prevStr := h.prev.InternalSQL()

	return fmt.Sprintf("%s HAVING %v", prevStr, h.condition.InternalSQL())
}

func (h *HavingClause[C]) Values() []any {
	return append(h.prev.Values(), h.condition.Values()...)
}

func (h *HavingClause[C]) Having(condition BinOpExpr[BoolBinop]) *OrderByClause[C] {
	h.condition = condition
	return newState[OrderByClause[C]](h)
}

type orderExpr struct {
	expr Expr
	dir  string
}

type OrderByClause[C Config] struct {
	Pager[C]
	orders []orderExpr
}

func (o *OrderByClause[C]) Prev() State { return o.prev }

func (o *OrderByClause[C]) Err() error { return nil }

func (o *OrderByClause[C]) InternalSQL() string {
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

func (o *OrderByClause[C]) Values() []any {
	values := o.prev.Values()

	for _, order := range o.orders {
		values = append(values, order.expr.Values()...)
	}

	return values
}

func (o *OrderByClause[C]) OrderBy(order ...orderExpr) *Pager[C] {
	o.orders = order
	return newState[Pager[C]](o)
}

type Pager[C Config] struct {
	ClosingQuery[C]
	limit  *int
	offset *int
}

func (p *Pager[C]) Prev() State { return p.prev }
func (p *Pager[C]) Err() error  { return nil }

func (p *Pager[C]) InternalSQL() string {
	sqlString := p.prev.InternalSQL()
	if p.limit != nil {
		sqlString += " LIMIT " + Placeholder
	}

	if p.offset != nil {
		sqlString += " OFFSET " + Placeholder
	}

	return sqlString
}

func (p *Pager[C]) Values() []any {
	values := p.prev.Values()

	if p.limit != nil {
		values = append(values, *p.limit)
	}

	if p.offset != nil {
		values = append(values, *p.offset)
	}

	return values
}

func (p *Pager[C]) Limit(limit int) *Pager[C] {
	p.limit = &limit
	return p
}

func (p *Pager[C]) Offset(offset int) *Pager[C] {
	p.offset = &offset
	return p
}

func newState[
	S any,
	PtrS interface {
		*S
		State
		SetPrev(State)
		setFirst(State)
	},
](prev State) PtrS {
	var state PtrS = new(S)
	state.SetPrev(prev)
	state.setFirst(state)
	return state
}
