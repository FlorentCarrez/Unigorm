package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type Select struct {
	db         *sql.DB
	distinct   bool
	selections []Expr
}

func (s *Select) Select(selections ...Expr) *FromClause {
	s.selections = append(s.selections, selections...)
	return &FromClause{prev: s}
}

func (s *Select) SelectDistinct(selections ...Expr) *FromClause {
	s.distinct = true
	return s.Select(selections...)
}

func (s *Select) DB() *sql.DB { return s.db }
func (*Select) Prev() State   { return nil }
func (*Select) Err() error    { return nil }

func (s *Select) SQLString() string {
	sqlString := "SELECT "

	for i, selection := range s.selections {
		sqlString += selection.SQLString()

		if i < len(s.selections)-1 {
			sqlString += ", "
		}
	}

	return sqlString
}

type FromClause struct {
	prev *Select
	from DataSource
}

func (f *FromClause) Prev() State {
	return f.prev
}

func (f *FromClause) DB() *sql.DB {
	return f.prev.DB()
}

func (f *FromClause) Err() error { return nil }

func (f *FromClause) SQLString() string {
	return f.prev.SQLString() + " FROM " + f.from.SQLString()
}

func (f *FromClause) From(source DataSource) *JoinsClause {
	f.from = source

	return newState[JoinsClause](f)
}

type JoinKind string

const (
	INNER JoinKind = "INNER"
	LEFT  JoinKind = "LEFT"
	RIGHT JoinKind = "RIGHT"
	FULL  JoinKind = "FULL"
	CROSS JoinKind = "CROSS"
)

type Join struct {
	kind   JoinKind
	source DataSource
	on     BinOpExpr[BoolBinop] // must be EarlyExpr
}

func (j Join) SQLString() string {
	return fmt.Sprintf(
		"%s JOIN %s ON %s",
		j.kind, j.source.SQLString(), j.on.SQLString(),
	)
}

type JoinsClause struct {
	WhereClause // JoinsClause are optional, so it can be a WhereClause instead
	from        State
	joins       []Join
}

func (j *JoinsClause) Prev() State {
	if j.from != nil {
		return j.from
	}

	return j.prev
}

func (j *JoinsClause) Err() error {
	var err error

	for i, join := range j.joins {
		if !join.on.IsEarlyExpr() {
			err = errors.Join(
				err,
				fmt.Errorf(
					"join n°%v: '%s', %s should be early expr (ON EarlyExpr)",
					i, join.SQLString(), join.on.SQLString(),
				),
			)
		}
	}

	return err
}

func (j *JoinsClause) SQLString() string {
	prevStr := j.prev.SQLString()

	for _, join := range j.joins {
		prevStr += " " + join.SQLString()
	}

	return prevStr
}

func (j *JoinsClause) Join(joinKind JoinKind, source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause {
	if len(j.joins) == 0 {
		j.from = j.prev
	}

	j.joins = append(j.joins, Join{kind: joinKind, source: source, on: on})

	j.prev = j

	return j
}
func (j *JoinsClause) DefaultJoin(source DataSource, on BinOpExpr[BoolBinop]) *JoinsClause {
	return j.Join(INNER, source, on)
}

type WhereClause struct {
	GroupByClause                      // Where is optional, so it can be GroupByClause instead
	condition     BinOpExpr[BoolBinop] // condition must be EarlyExpr
}

func (w *WhereClause) Prev() State {
	return w.prev
}

func (w *WhereClause) Err() error {
	if !w.condition.IsEarlyExpr() {
		return errors.New("where condition should be early expr (WHERE EarlyExpr)")
	}

	return nil
}

func (w *WhereClause) SQLString() string {
	prevStr := w.prev.SQLString()

	return fmt.Sprintf("%s WHERE %s", prevStr, w.condition.SQLString())
}

func (w *WhereClause) Where(condition BinOpExpr[BoolBinop]) *GroupByClause {
	w.condition = condition
	return newState[GroupByClause](w)
}

type GroupByClause struct {
	HavingClause
	exprs []Expr // all exprs must me EarlyExpr
}

func (g *GroupByClause) Prev() State {
	return g.prev
}

func (g *GroupByClause) Err() error {
	var err error

	for i, expr := range g.exprs {
		if !expr.IsEarlyExpr() {
			err = errors.Join(
				err,
				fmt.Errorf(
					"expr n°%v: '%s' should be early expr (GROUP BY EarlyExpr)",
					i, expr.SQLString(),
				),
			)
		}
	}

	return err
}

func (g *GroupByClause) SQLString() string {
	prevStr := g.prev.SQLString()

	sqlString := prevStr + " GROUP BY "

	for i, field := range g.exprs {
		sqlString += field.SQLString()

		if i < len(g.exprs)-1 {
			sqlString += ", "
		}
	}

	return sqlString
}

func (g *GroupByClause) GroupBy(exprs ...Expr) *HavingClause {
	g.exprs = exprs
	return newState[HavingClause](g)
}

type HavingClause struct {
	OrderByClause
	condition BinOpExpr[BoolBinop]
}

func (h *HavingClause) Prev() State { return h.prev }

func (h *HavingClause) Err() error { return nil }

func (h *HavingClause) SQLString() string {
	prevStr := h.prev.SQLString()

	return fmt.Sprintf("%s HAVING %v", prevStr, h.condition.SQLString())
}

func (h *HavingClause) Having(condition BinOpExpr[BoolBinop]) State {
	h.condition = condition
	return newState[OrderByClause](h)
}

type orderExpr struct {
	expr Expr
	dir  string
}

type OrderByClause struct {
	Pager
	orders []orderExpr
}

func (o *OrderByClause) Prev() State { return o.prev }

func (o *OrderByClause) Err() error { return nil }

func (o *OrderByClause) SQLString() string {
	prevStr := o.prev.SQLString()

	sqlString := prevStr + " ORDER BY "

	for i, order := range o.orders {
		sqlString += order.expr.SQLString() + " " + order.dir
		if i < len(o.orders)-1 {
			sqlString += ", "
		}
	}

	return sqlString
}

func (o *OrderByClause) OrderBy(order ...orderExpr) *Pager {
	o.orders = order
	return newState[Pager](o)
}

type Pager struct {
	ClosingQuery
	limit  *int
	offset *int
}

func (p *Pager) Prev() State { return p.prev }
func (p *Pager) Err() error  { return nil }

func (p *Pager) SQLString() string {
	sqlString := p.prev.SQLString()
	if p.limit != nil {
		sqlString += " LIMIT " + fmt.Sprint(*p.limit)
	}

	if p.offset != nil {
		sqlString += " OFFSET " + fmt.Sprint(*p.offset)
	}

	return sqlString
}

func (p *Pager) Limit(limit int) *Pager {
	p.limit = &limit
	return p
}

func (p *Pager) Offset(offset int) *Pager {
	p.offset = &offset
	return p
}

type ClosingQuery struct {
	prev State
}

func (c *ClosingQuery) SetPrev(prev State) {
	c.prev = prev
}

func (c *ClosingQuery) DB() *sql.DB {
	return c.prev.DB()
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
