package query

type DataSource interface {
	SQLCode
	dataSource()
}

type table struct {
	name string
	as   string
}

func Table(name string) DataSource {
	return table{name: name}
}

func TableAs(name, as string) DataSource {
	return table{name: name, as: as}
}

func (table) dataSource() {}

func (t table) SQLCode() (string, []any) {
	sqlString := t.name

	if t.as != "" {
		sqlString += " AS " + t.as
	}

	return sqlString, nil
}

type subQuery struct {
	Query
	as string
}

func SubQuery(query Query, as string) DataSource {
	return subQuery{Query: query, as: as}
}

func (subQuery) dataSource() {}

func (s subQuery) SQLCode() (string, []any) {
	code, values := s.Query.SQLCode()
	return "(" + code + ") AS " + s.as, values
}
