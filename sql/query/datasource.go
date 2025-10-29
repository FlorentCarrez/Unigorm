package query

type DataSource interface {
	SQLElement
	dataSource()
}

type TableSource struct {
	name string
	as   string
}

func Table(name string) TableSource {
	return TableSource{name: name}
}

func TableAs(name, as string) TableSource {
	return TableSource{name: name, as: as}
}

func (TableSource) dataSource() {}

func (t TableSource) InternalSQL() string {
	sqlString := t.name

	if t.as != "" {
		sqlString += " AS " + t.as
	}

	return sqlString
}

func (t TableSource) Values() []any { return nil }

type subQuery struct {
	SQLCode
	as string
}

func SubQuery(query SQLCode, as string) DataSource {
	return subQuery{SQLCode: query, as: as}
}

func (subQuery) dataSource() {}

func (s subQuery) InternalSQL() string {
	return "(" + s.SQLCode.InternalSQL() + ") AS " + s.as
}

func (s subQuery) Values() []any { return s.SQLCode.Values() }
