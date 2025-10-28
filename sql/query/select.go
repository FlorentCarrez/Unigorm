package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type Select[C Config] struct {
	database   *sql.DB
	distinct   bool
	selections []Expr
}

func (s *Select[C]) Select(selections ...Expr) *FromClause[C] {
	s.selections = append(s.selections, selections...)
	return &FromClause[C]{prev: s}
}

func (s *Select[C]) SelectDistinct(selections ...Expr) *FromClause[C] {
	s.distinct = true
	return s.Select(selections...)
}

func (s *Select[C]) QueryDB() *sql.DB { return s.database }
func (*Select[C]) Prev() State        { return nil }
func (*Select[C]) Err() error         { return nil }

func (s *Select[C]) SQLCode() (string, []any) {
	var (
		values []any

		sqlString = "SELECT "
	)

	for i, selection := range s.selections {
		code, v := selection.SQLCode()

		sqlString += code
		values = append(values, v...)

		if i < len(s.selections)-1 {
			sqlString += ", "
		}
	}

	return sqlString, values
}

type FromClause[C Config] struct {
	prev *Select[C]
	from DataSource
}

func (f *FromClause[C]) Prev() State {
	return f.prev
}

func (f *FromClause[C]) QueryDB() *sql.DB {
	return f.prev.QueryDB()
}

func (f *FromClause[C]) Err() error { return nil }

func (f *FromClause[C]) SQLCode() (string, []any) {
	var (
		sqlCode, sqlValues   = f.prev.SQLCode()
		fromCode, fromValues = f.from.SQLCode()
	)

	return sqlCode + " FROM " + fromCode, append(sqlValues, fromValues...)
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

func (j Join[C]) SQLCode() (string, []any) {
	var (
		sourceCode, sourceValues = j.source.SQLCode()
		onCode, onValues         = j.on.SQLCode()
	)

	return fmt.Sprintf(
		"%s JOIN %s ON %s",
		j.kind, sourceCode, onCode,
	), append(sourceValues, onValues...)
}

type JoinsClause[C Config] struct {
	WhereClause[C] // JoinsClause are optional, so it can be a WhereClause instead
	from           State
	joins          []Join[C]
}

func (j *JoinsClause[C]) Prev() State {
	if j.from != nil {
		return j.from
	}

	return j.prev
}

func (j *JoinsClause[C]) Err() error {
	var err error

	for i, join := range j.joins {
		if !join.on.IsEarlyExpr() {
			joinCode, _ := join.SQLCode()
			err = errors.Join(
				err,
				fmt.Errorf(
					"join n°%v: '%s', ON clause should be early expr (ON EarlyExpr)",
					i, joinCode,
				),
			)
		}
	}

	return err
}

func (j *JoinsClause[C]) SQLCode() (string, []any) {
	var (
		prevStr   string
		prevValue []any
	)

	if j.from != nil {
		prevStr, prevValue = j.from.SQLCode()
	} else {
		prevStr, prevValue = j.prev.SQLCode()
	}

	for _, join := range j.joins {
		joinCode, joinValues := join.SQLCode()
		prevStr += " " + joinCode
		prevValue = append(prevValue, joinValues...)
	}

	return prevStr, prevValue
}

func (j *JoinsClause[C]) Join(joinKind JoinKind, source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause[C] {
	if len(j.joins) == 0 {
		j.from = j.prev
	}

	j.joins = append(j.joins, Join[C]{kind: joinKind, source: source, on: on})

	j.prev = j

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

func (w *WhereClause[C]) SQLCode() (string, []any) {
	var (
		prevStr, prevValues            = w.prev.SQLCode()
		conditionCode, conditionValues = w.condition.SQLCode()
	)

	return fmt.Sprintf("%s WHERE %s", prevStr, conditionCode),
		append(prevValues, conditionValues...)
}

func (w *WhereClause[C]) Where(condition BinOpExpr[BoolBinop], and ...BinOpExpr[BoolBinop]) *WhereClause2[C] {
	w.GroupByClause.prev = w
	w.condition = condition

	for _, cond := range and {
		w.condition = And(w.condition, cond)
	}

	return (*WhereClause2[C])(w)
}

func (w *WhereClause[C]) SetPrev(prev State) {
	w.prev = prev
}

type WhereClause2[C Config] WhereClause[C]

func (w *WhereClause2[C]) Prev() State {
	return w.prev
}

func (w *WhereClause2[C]) Err() error {
	return (*WhereClause[C])(w).Err()
}

func (w *WhereClause2[C]) SQLCode() (string, []any) {
	return (*WhereClause[C])(w).SQLCode()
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
	exprs []Expr // all exprs must me EarlyExpr
}

func (g *GroupByClause[C]) Prev() State {
	return g.prev
}

func (g *GroupByClause[C]) Err() error {
	var err error

	for i, expr := range g.exprs {
		if !expr.IsEarlyExpr() {
			code, _ := expr.SQLCode()
			err = errors.Join(
				err,
				fmt.Errorf(
					"expr n°%v: '%s' should be early expr (GROUP BY EarlyExpr)",
					i, code,
				),
			)
		}
	}

	return err
}

func (g *GroupByClause[C]) SQLCode() (string, []any) {
	if len(g.exprs) == 0 {
		return g.prev.SQLCode()
	}

	code, values := g.prev.SQLCode()

	code = code + " GROUP BY "

	for i, field := range g.exprs {
		c, v := field.SQLCode()

		code += c
		values = append(values, v...)

		if i < len(g.exprs)-1 {
			code += ", "
		}
	}

	return code, values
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

func (h *HavingClause[C]) SQLCode() (string, []any) {
	var (
		prevCode, prevValues           = h.prev.SQLCode()
		conditionCode, conditionValues = h.condition.SQLCode()
	)

	return fmt.Sprintf("%s HAVING %v", prevCode, conditionCode),
		append(prevValues, conditionValues...)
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

func (o *OrderByClause[C]) SQLCode() (string, []any) {
	code, values := o.prev.SQLCode()

	code = code + " ORDER BY "

	for i, order := range o.orders {
		exprCode, exprValues := order.expr.SQLCode()

		code += exprCode + " " + order.dir
		values = append(values, exprValues...)

		if i < len(o.orders)-1 {
			code += ", "
		}
	}

	return code, values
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

func (p *Pager[C]) SQLCode() (string, []any) {
	code, values := p.prev.SQLCode()

	if p.limit != nil {
		code += " LIMIT " + fmt.Sprint(*p.limit)
	}

	if p.offset != nil {
		code += " OFFSET " + fmt.Sprint(*p.offset)
	}

	return code, values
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
	},
](prev State) PtrS {
	var state PtrS = new(S)
	state.SetPrev(prev)
	return state
}
