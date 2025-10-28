package query

type DataSource interface {
	SQLElement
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

func (t table) InternalSQL() string {
	sqlString := t.name

	if t.as != "" {
		sqlString += " AS " + t.as
	}

	return sqlString
}

func (t table) Values() []any { return nil }

type subQuery struct {
	Query
	as string
}

func SubQuery(query Query, as string) DataSource {
	return subQuery{Query: query, as: as}
}

func (subQuery) dataSource() {}

func (s subQuery) InternalSQL() string {
	return "(" + s.Query.InternalSQL() + ") AS " + s.as
}

func (s subQuery) Values() []any { return s.Query.Values() }
