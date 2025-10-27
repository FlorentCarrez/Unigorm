package query

import "database/sql"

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

func (f *FromClause) From(source DataSource) {
	f.from = source
}
