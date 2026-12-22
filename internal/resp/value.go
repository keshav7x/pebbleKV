package resp

type Type byte

const (
	SimpleString Type = '+'
	Error        Type = '-'
	Integer      Type = ':'
	BulkString   Type = '$'
	Array        Type = '*'
)

type Value struct {
	Kind byte
	Str  string
	Int  int64
	Arr  []Value
	Null bool
}

func NewValue() *Value {
	return &Value{}
}
