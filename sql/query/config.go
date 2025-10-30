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

type ConflictHandler interface {
	HandleConflict(insert GenericInsert) error
}

type ConfigMethods interface {
	Placeholder(query string, args []any) (string, []any)
	Pagination() Pagination
	NewConflictHandler() ConflictHandler
	Returning() Returning
}

type Config interface {
	~struct{}
	ConfigMethods
}

/*
Hopefully, the proposal https://github.com/golang/go/issues/75883 will be accepted and present in future go version.

It would allow us to update the `Config` constraint and the `ConfigMethods` like so:

```go
type Config[C Config[C]] interface {
	~struct{}
	ConfigMethods[C]
}

type ConfigMethods[C Config[C]] interface {
	// ...
}

Thus, the method `NewConflictHandlerOld` would be able to return `ConflictHandler[C]`
making it sure the underlying type is from the current config.
By doing this, the `ConflictHandler[C]` interface would have method : `HandleConflict(*InsertClause[C]) error`


*/
