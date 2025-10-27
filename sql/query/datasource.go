package query

type DataSource interface {
	dataSource()
	SQLString() string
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

func (t table) SQLString() string {
	sqlString := t.name

	if t.as != "" {
		sqlString += " AS " + t.as
	}

	return sqlString
}

type subQuery struct {
	State
	as string
}

func SubQuery(query State, as string) DataSource {
	return subQuery{State: query, as: as}
}

func (subQuery) dataSource() {}

func (s subQuery) SQLString() string {
	return "(" + s.State.SQLString() + ") AS " + s.as
}
