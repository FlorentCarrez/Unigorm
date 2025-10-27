package query

type Field string

func (f Field) Expr() Expr      { return f }
func (Field) IsEarlyExpr() bool { return true }
func (f Field) SQLString() string {
	return string(f)
}
