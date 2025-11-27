package query

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"

	"github.com/jmoiron/sqlx"
)

type RawBuilder[C Config] struct {
	Selecter[C]
	Inserter[C]
	Updater[C]
}

func NewRawBuilder[C Config](db *sqlx.DB) *RawBuilder[C] {
	return &RawBuilder[C]{
		Selecter[C]{db: db},
		Inserter[C]{db: db},
		Updater[C]{db: db},
	}
}

type RawQuery[C Config] struct {
	last      Clause
	returning []Expr
	config    C
}

func (r RawQuery[C]) DB() *sqlx.DB {
	return r.last.DB()
}

func (r RawQuery[C]) InternalSQL() string {
	return r.last.InternalSQL()
}

func (r RawQuery[C]) Values() []any {
	return r.last.Values()
}

func (r RawQuery[C]) String() string { return Stringify(r) }

func (r RawQuery[C]) SQLCode() (string, []any) {
	return r.config.Placeholder(r.InternalSQL(), r.Values())
}

func (r RawQuery[C]) Query(ctx context.Context) (*sqlx.Rows, error) {
	code, values := r.SQLCode()

	if err := r.last.Err(); err != nil {
		return nil, err
	}

	return r.DB().QueryxContext(ctx, code, values...)
}

func (r RawQuery[C]) Run(ctx context.Context) ([]map[string]any, error) {
	rows, err := r.Query(ctx)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []map[string]any

	for rows.Next() {
		result := make(map[string]any)

		if err := rows.MapScan(result); err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	return results, nil
}

func (r RawQuery[C]) RunInto(ctx context.Context, res any) error {
	code, values := r.SQLCode()

	if err := r.last.Err(); err != nil {
		return err
	}

	typ := reflect.TypeOf(res)

	switch typ.Kind() {
	case reflect.Ptr:
		typ = typ.Elem()
	default:
		return fmt.Errorf("expected a pointer to a struct; got %s", typ.Kind())
	}

	if typ.Kind() != reflect.Array || typ.Elem().Kind() != reflect.Slice {
		return r.DB().GetContext(ctx, res, code, values...)
	}

	return r.DB().SelectContext(ctx, res, code, values...)
}

// ------- stmt

type RawStmt[C Config] struct {
	last     Clause
	prepared bool
	config   C
}

func (r RawStmt[C]) DB() *sqlx.DB {
	return r.last.DB()
}

func (r RawStmt[C]) InternalSQL() string {
	return r.last.InternalSQL()
}

func (r RawStmt[C]) Values() []any {
	return r.last.Values()
}

func (r RawStmt[C]) String() string { return Stringify(r) }

func (r *RawStmt[C]) SQLCode() (string, []any, error) {
	if err := r.prepare(); err != nil {
		return "", nil, err
	}

	code, vals := r.config.Placeholder(r.InternalSQL(), r.Values())

	return code, vals, nil
}

func (r *RawStmt[C]) prepare() error {
	if r.prepared {
		return nil
	}

	first := r.last

	for first.Prev() != nil {
		first = first.Prev()
	}

	if inserter, ok := first.(*Inserter[C]); ok {
		if inserter.conflictHandler2 != nil {
			if err := inserter.conflictHandler2.HandleConflict(inserter); err != nil {
				return err
			}
		}
	}

	for r.last.Next() != nil && r.last.Next() != r.last {
		r.last = r.last.Next()
	}

	r.prepared = true

	return nil
}

func (r *RawStmt[C]) Run(ctx context.Context) (sql.Result, error) {
	if err := r.prepare(); err != nil {
		return nil, err
	}

	if err := r.last.Err(); err != nil {
		return nil, err
	}

	code, values, err := r.SQLCode()

	if err != nil {
		return nil, err
	}

	return r.DB().ExecContext(ctx, code, values...)
}

type ReturningRawStmt[C Config] struct {
	RawStmt[C]
}

func (r ReturningRawStmt[C]) Returning(expr ...Expr) *RawQuery[C] {
	returning := r.config.Returning()

	var errMsg string

	if err := r.prepare(); err != nil {
		errMsg = err.Error()
	}

	if returning == nil {
		errMsg = "No Returning clause - impossible to use a returning clause with that SQL configuration"
	}

	if errMsg != "" {
		return NewClosingSQL[C, *RawQuery[C]](errorClause[Clause]{
			Clause: r.last,
			msg:    errMsg,
		}).End()
	}

	returning.SetPrev(r.last)
	returning.SetReturning(expr...)

	return NewClosingSQL[C, *RawQuery[C]](returning).End()
}

type returnedValue interface {
	GetReturnedValues() []Expr
}
