package query

// Expr represents all the sql expressions
type Expr interface {
	SQLString() string
	Expr() Expr
	IsEarlyExpr() bool
}
