package query

import "database/sql"

type Select struct {
	db         *sql.DB
	distinct   bool
	selections []Expr
}

func (s *Select) Select(selections ...Expr) {
	s.selections = append(s.selections, selections...)
}

func (s *Select) SelectDistinct(selections ...Expr) {
	s.distinct = true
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
