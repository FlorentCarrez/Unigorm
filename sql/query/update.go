package query

import (
	"errors"
	"github.com/jmoiron/sqlx"
)

type Updater[C Config] = UpdateClause[C]

type UpdateClause[C Config] struct {
	BasicClause
	db    *sqlx.DB
	table TableSource
}

func (u *UpdateClause[C]) DB() *sqlx.DB { return u.db }
func (u *UpdateClause[C]) InternalSQL() string {
	code := "UPDATE " + u.table.InternalSQL()

	if u.Prev() != nil {
		return u.Prev().InternalSQL() + " " + code
	}

	return code
}
func (u *UpdateClause[C]) Values() []any {
	values := u.table.Values()

	if u.Prev() != nil {
		return append(u.Prev().Values(), values...)
	}

	return values
}

func (u *UpdateClause[C]) Update(table TableSource) *SetClause[C] {
	u.table = table

	return newClause[SetClause[C]](u)
}

type Assignment struct {
	Field Field
	Value Expr
}

type SetClause[C Config] struct {
	UpdateFilter[C]
	prev *UpdateClause[C]
	sets []Assignment
}

func (s *SetClause[C]) InternalSQL() string {
	code := s.Prev().InternalSQL() + " SET "

	for idx, set := range s.sets {
		code += set.Field.InternalSQL() + " = " + set.Value.InternalSQL()

		if idx < len(s.sets)-1 {
			code += ", "
		}
	}

	return code
}
func (s *SetClause[C]) Values() []any {
	values := s.Prev().Values()

	for _, set := range s.sets {
		values = append(values, set.Value.Values()...)
	}

	return values
}

func (s *SetClause[C]) Err() error {
	var err error

	if len(s.sets) == 0 {
		err = errors.New("no set clause")
	}

	return errors.Join(s.prev.Err(), err)
}

func (s *SetClause[C]) DB() *sqlx.DB { return s.prev.DB() }
func (s *SetClause[C]) Prev() Clause { return s.prev }
func (s *SetClause[C]) setPrev(c *UpdateClause[C]) {
	s.UpdateFilter.SetPrev(s)
	s.next = &s.UpdateFilter
	s.prev = c
}

func (s *SetClause[C]) Set(field Field, value Expr) *SetClause[C] {
	s.sets = append(s.sets, Assignment{field, value})
	return s
}

type UpdateFilter[C Config] struct {
	GenericBasicClause[*SetClause[C], Clause]
	conditions BinOpExpr[BoolBinop]
}

func (u *UpdateFilter[C]) InternalSQL() string {
	return u.Prev().InternalSQL() + " WHERE " + u.conditions.InternalSQL()
}
func (u *UpdateFilter[C]) Values() []any { return append(u.Prev().Values(), u.conditions.Values()...) }

func (u *UpdateFilter[C]) Where(condition BinOpExpr[BoolBinop], ands ...BinOpExpr[BoolBinop]) *UpdateFilter[C] {
	u.conditions = condition

	for _, and := range ands {
		u.conditions = And(u.conditions, and)
	}

	return u
}

func (u *UpdateFilter[C]) Or(condition BinOpExpr[BoolBinop], ands ...BinOpExpr[BoolBinop]) *UpdateFilter[C] {
	for _, and := range ands {
		condition = And(condition, and)
	}

	u.conditions = Or(u.conditions, condition)

	return u
}

func (u *UpdateFilter[C]) End() *ReturningRawStmt[C] {
	return NewClosingSQL[C, *ReturningRawStmt[C]](u).End()
}
