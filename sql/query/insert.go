package query

import (
	"database/sql"
	"errors"
	"fmt"
)

type OnConflict[C Config] struct {
}

type GenericInsert interface {
	Clause
	getConflictHandler() Clause
	insertClause()
}

type Inserter[C Config] = InsertClause[C]

type InsertClause[C Config] struct {
	BasicClause
	db              *sql.DB
	table           TableSource
	cols            []Field
	conflictHandler Clause // TODO: just need SQLElement
}

func (i *InsertClause[C]) insertClause()              {}
func (i *InsertClause[C]) getConflictHandler() Clause { return i.conflictHandler }

func (i *InsertClause[C]) InternalSQL() string {
	var code string

	if i.Prev() != nil {
		code = i.Prev().InternalSQL() + " "
	}

	code += "INSERT INTO " + i.table.InternalSQL() + " ("

	for idx, col := range i.cols {
		code += col.InternalSQL()

		if idx < len(i.cols)-1 {
			code += ", "
		}
	}

	return code + ")"
}
func (i *InsertClause[C]) Values() []any { return nil }

func (i *InsertClause[C]) DB() *sql.DB  { return i.db }
func (i *InsertClause[C]) Prev() Clause { return nil }
func (i *InsertClause[C]) Err() error   { return nil }

func (i *InsertClause[C]) InsertInto(table TableSource, cols []Field) *ConflictClause[C] {
	i.table = table
	i.cols = cols

	return newState[ConflictClause[C]](i)
}

type ConflictClause[C Config] struct {
	InsertValues[C]
	inserter *InsertClause[C]
}

func (c *ConflictClause[C]) setPrev(prev *InsertClause[C]) {
	c.InsertValues.SetPrev(prev)
	c.inserter = prev
}

func (c *ConflictClause[C]) OnConflict(conflictSetup ConflictHandlerSetup) *InsertValues[C] {
	var (
		conf          C
		conflict, err = conflictSetup(conf.NewConflictHandler())
	)

	if err != nil {
		errorClause := &errorClause[Clause]{
			Clause: c,
			msg:    err.Error(),
		}

		c.inserter.SetNext(errorClause)

		next := &InsertValues[C]{
			GenericBasicClause: GenericBasicClause[Clause, Clause]{
				prev: errorClause,
				next: c.next,
			},
		}

		c.setNext(next)

		return next
	}

	c.inserter.conflictHandler = conflict

	return &c.InsertValues
}

type InsertValues[C Config] struct {
	GenericBasicClause[Clause, Clause]
	isSelect bool
	values   [][]Expr // must be early expr
}

func (i *InsertValues[C]) InternalSQL() string {
	code := i.Prev().InternalSQL()

	if i.isSelect {
		return code
	}
	code += " VALUES "

	for idx, vals := range i.values {
		code += "("
		for idx, val := range vals {
			code += val.InternalSQL()

			if idx < len(vals)-1 {
				code += ", "
			}
		}

		code += ")"

		if idx < len(i.values)-1 {
			code += ", "
		}
	}

	return code
}

func (i *InsertValues[C]) Values() []any {
	values := i.Prev().Values()

	if i.isSelect {
		return values
	}

	for _, vals := range i.values {
		for _, val := range vals {
			values = append(values, val.Values()...)
		}
	}

	return values
}

func (i *InsertValues[C]) Err() error {
	if i.isSelect {
		return i.Prev().Err()
	}

	err := i.Prev().Err()

	for idx, vals := range i.values {
		for _, val := range vals {
			if !val.IsEarlyExpr() {
				err = errors.Join(
					err,
					fmt.Errorf(
						"values should be early expr (value n°%v with: '%s')",
						idx, val.InternalSQL(),
					),
				)
			}
		}
	}

	return err
}

func (i *InsertValues[C]) With(values ...[]Expr) Closer[C, *ReturningRawStmt[C]] {
	i.values = values

	return newClosingSQL[C, *ReturningRawStmt[C]](i)
}

func (i *InsertValues[C]) selectClause() *SelectClause[C, *RawStmt[C]] {
	i.isSelect = true

	selectClause := &SelectClause[C, *RawStmt[C]]{
		BasicClause: BasicClause{prev: i.Prev()},
		db:          i.DB(),
	}

	i.prev.SetNext(selectClause)

	return selectClause
}

func (i *InsertValues[C]) Select(field ...Expr) *FromClause[C, *RawStmt[C]] {
	return i.selectClause().Select(field...)
}

func (i *InsertValues[C]) SelectDistinct(field ...Expr) *FromClause[C, *RawStmt[C]] {
	return i.selectClause().SelectDistinct(field...)
}

type DefaultConflictHandler struct {
	*InsertClause[DefaultConfig]
	action string
}

func (d DefaultConflictHandler) InternalSQL() string {
	return "INSERT OR " + d.action + " INTO " + d.table.InternalSQL()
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

func (d *DefaultConflictHandler) handle(inserter *InsertClause[DefaultConfig]) {
	d.InsertClause = inserter
	inserter.Next().SetPrev(d)
}

type ConflictHandlerSetup func(Clause) (Clause, error)

func Do[C any, PtrC interface {
	*C
	Clause
}](fs ...func(C) (C, error)) ConflictHandlerSetup {
	return do[PtrC](func(c PtrC) (PtrC, error) {
		if c == nil {
			return nil, errors.New("conflict handler is nil")
		}

		if len(fs) == 0 {
			return c, nil
		}

		var (
			res = *c
			err error
		)

		for idx, f := range fs {
			res, err = f(res)

			if err != nil {
				return c, fmt.Errorf("conflict handler error on %vth setup function: %w", idx, err)
			}
		}

		*c = res
		return c, nil
	}).ToResolveIt
}

type do[C Clause] func(C) (C, error)

func (c do[C]) ToResolveIt(e Clause) (Clause, error) {
	clause, ok := e.(C)
	if !ok {
		return nil, errors.New("conflict handler is not of the right type")
	}

	return c(clause)
}
