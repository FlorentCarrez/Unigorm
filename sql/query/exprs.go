package query

import "fmt"

type Field string

func (f Field) Expr() Expr      { return f }
func (Field) IsEarlyExpr() bool { return true }
func (f Field) SQLString() string {
	return string(f)
}

// ---------------------------------

type Aggregation struct {
	// config
	Name  string
	Field Field
}

func (a Aggregation) SQLString() string {
	return a.Name + "(" + a.Field.SQLString() + ")"
}

func (a Aggregation) Expr() Expr      { return a }
func (Aggregation) IsEarlyExpr() bool { return false }

// ---------------------------------

type LiteralExpr struct {
	value any
}

func Literal(value any) LiteralExpr {
	return LiteralExpr{value: value}
}

func (l LiteralExpr) SQLString() string {
	return fmt.Sprint(l.value)
}

func (l LiteralExpr) Expr() Expr      { return l }
func (LiteralExpr) IsEarlyExpr() bool { return true }
