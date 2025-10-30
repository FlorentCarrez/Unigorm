package query

import (
	"database/sql"
)

type RawBuilder[C Config] struct {
	Selecter[C]
	Inserter[C]
}

func NewRawBuilder[C Config](db *sql.DB) *RawBuilder[C] {
	return &RawBuilder[C]{
		Selecter[C]{db: db},
		Inserter[C]{db: db},
	}
}

type RawQuery[C Config] struct {
	last      Clause
	returning []Expr
	config    C
}

func (r RawQuery[C]) DB() *sql.DB {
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

func (r RawQuery[C]) Run() ([]map[string]any, error) {
	code, values := r.SQLCode()

	if err := r.last.Err(); err != nil {
		return nil, err
	}

	rows, err := r.DB().Query(code, values...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var results []map[string]any

	for rows.Next() {
		cols := r.returning
		rowsRef := make([]any, len(cols))

		for i := range rowsRef {
			rowsRef[i] = new(any)
		}

		if err := rows.Scan(rowsRef...); err != nil {
			return nil, err
		}

		result := make(map[string]any, len(cols))

		for i, col := range cols {
			result[Stringify(col)] = *rowsRef[i].(*any)
		}

		results = append(results, result)
	}

	return results, nil
}

// ------- stmt

type RawStmt[C Config] struct {
	last     Clause
	prepared bool
	config   C
}

func (r RawStmt[C]) DB() *sql.DB {
	return r.last.DB()
}

func (r RawStmt[C]) InternalSQL() string {
	return r.last.InternalSQL()
}

func (r RawStmt[C]) Values() []any {
	return r.last.Values()
}

func (r RawStmt[C]) String() string { return Stringify(r) }

func (r RawStmt[C]) SQLCode() (string, []any) {
	r.prepare()
	return r.config.Placeholder(r.InternalSQL(), r.Values())
}

func (r RawStmt[C]) prepare() {
	if r.prepared {
		return
	}

	first := r.last

	for first.Prev() != nil {
		first = first.Prev()
	}

	if inserter, ok := first.(*Inserter[C]); ok {

		if err := r.config.HandleConflict(inserter); err != nil {
			r.last = errorClause[Clause]{
				Clause: r.last,
				msg:    err.Error(),
			}
		}
	}
}

func (r RawStmt[C]) Run() (sql.Result, error) {
	r.prepare()

	if err := r.last.Err(); err != nil {
		return nil, err
	}

	code, values := r.SQLCode()

	return r.DB().Exec(code, values...)
}

type ReturningRawStmt[C Config] struct {
	RawStmt[C]
}

func (r ReturningRawStmt[C]) Returning(expr ...Expr) *RawQuery[C] {
	returning := r.config.Returning()

	r.prepare()

	if returning == nil {
		return NewClosingSQL[C, *RawQuery[C]](errorClause[Clause]{
			Clause: r.last,
			msg:    "No Returning clause - impossible to use a returning clause with that SQL configuration",
		}).End()
	}

	returning.SetPrev(r.last)
	returning.SetReturning(expr...)

	return NewClosingSQL[C, *RawQuery[C]](returning).End()
}

type returnedValue interface {
	GetReturnedValues() []Expr
}
