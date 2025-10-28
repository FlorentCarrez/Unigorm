package query

type Field string

func (f Field) Expr() Expr               { return f }
func (Field) IsEarlyExpr() bool          { return true }
func (f Field) SQLCode() (string, []any) { return string(f), nil }

// ---------------------------------

type Aggregation struct {
	// config
	Name  string
	Field Field
}

func (a Aggregation) SQLCode() (string, []any) {
	field, _ := a.Field.SQLCode()
	return a.Name + "(" + field + ")", nil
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

func (l LiteralExpr) SQLCode() (string, []any) {
	return placeholder, []any{l.value}
}

func (l LiteralExpr) Expr() Expr      { return l }
func (LiteralExpr) IsEarlyExpr() bool { return true }

// ------------------------------------

// BinOps is a basic private interface that represents all binary operators
type BinOps interface {
	Binop | BoolBinop
	String() string
	Binop() Binop
}

// Binop represents non boolean binary operators
type Binop string

func (b Binop) Binop() Binop   { return b }
func (b Binop) String() string { return string(b) }

type BoolBinop string

func (b BoolBinop) Binop() Binop   { return Binop(b) }
func (b BoolBinop) String() string { return string(b) }

const (
	PLUS     = Binop("+")
	MINUS    = Binop("-")
	MULTIPLY = Binop("*")
	DIVIDE   = Binop("/")

	EQUAL                 = BoolBinop("=")
	NOT_EQUAL             = BoolBinop("<>")
	GREATER_THAN          = BoolBinop(">")
	LESS_THAN             = BoolBinop("<")
	GREATER_THAN_OR_EQUAL = BoolBinop(">=")
	LESS_THAN_OR_EQUAL    = BoolBinop("<=")
	AND                   = BoolBinop("AND")
	OR                    = BoolBinop("OR")
)

func Plus(left, right Expr) BinOpExpr[Binop] {
	return BinOpExpr[Binop]{
		Left:     left,
		Operator: PLUS,
		Right:    right,
	}
}

func Eq(left, right Expr) BinOpExpr[BoolBinop] {
	return BinOpExpr[BoolBinop]{
		Left:     left,
		Right:    right,
		Operator: EQUAL,
	}
}

func And(left, right Expr) BinOpExpr[BoolBinop] {
	return BinOpExpr[BoolBinop]{
		Left:     left,
		Right:    right,
		Operator: AND,
	}
}

func Or(left, right Expr) BinOpExpr[BoolBinop] {
	return BinOpExpr[BoolBinop]{
		Left:     left,
		Right:    right,
		Operator: OR,
	}
}

type BinOpExpr[OP BinOps] struct {
	Left     Expr
	Operator OP
	Right    Expr
}

func (b BinOpExpr[OP]) SQLCode() (string, []any) {
	var (
		leftCode, leftValues   = b.Left.SQLCode()
		rightCode, rightValues = b.Right.SQLCode()
	)

	return leftCode + " " + b.Operator.String() + " " + rightCode, append(leftValues, rightValues...)
}

func (b BinOpExpr[OP]) Expr() Expr { return b }

func (b BinOpExpr[OP]) IsEarlyExpr() bool {
	return b.Left.IsEarlyExpr() && b.Right.IsEarlyExpr()
}
