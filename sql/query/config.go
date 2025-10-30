package query

const Placeholder = "\x00"

type Pagination interface {
	SQLElement
	SetLimit(limit int)
	SetOffset(offset int)
	Limit() *int
	Offset() *int
}

type Returning interface {
	Clause
	SetPrev(prev Clause)
	SetReturning(expr ...Expr)
}

type ConfigMethods interface {
	Placeholder(query string, args []any) (string, []any)
	Pagination() Pagination
	HandleConflict(inserter GenericInsert) error
	NewConflictHandler() Clause
	Returning() Returning
}

type Config interface {
	~struct{}
	ConfigMethods
}
