package common

type dataType = rune

const (
	TYPE_SIMPLE_STRING dataType = '+'
	TYPE_SIMPLE_ERROR  dataType = '-'
	TYPE_INTEGER       dataType = ':'
	TYPE_BULK_STRING   dataType = '$' // $-1\r\n ==> null string (special case)
	TYPE_ARRAY         dataType = '*' // *-1\r\n ==> null array
)

type RespValue struct {
	t dataType
	v any
}

func NewRespValue(t dataType, v any) *RespValue {
	return &RespValue{
		t: t,
		v: v,
	}
}

func (r *RespValue) Type() dataType {
	return r.t
}

func (r *RespValue) Value() any {
	return r.v
}

type BulkString struct {
	len    int
	value  string
	isNull bool
}

func NewBulkString(len int, value string, isNull bool) *BulkString {
	return &BulkString{
		len:    len,
		value:  value,
		isNull: isNull,
	}
}

func (s *BulkString) Value() string { return s.value }
func (s *BulkString) Len() int      { return s.len }
func (s *BulkString) IsNull() bool  { return s.isNull }

type RespArray struct {
	len    int
	value  []*RespValue
	isNull bool
}

func NewRespArray(len int, value []*RespValue, isNull bool) *RespArray {
	return &RespArray{
		len:    len,
		value:  value,
		isNull: isNull,
	}
}

func (a *RespArray) Value() []*RespValue { return a.value }
func (a *RespArray) Len() int            { return a.len }
func (a *RespArray) IsNull() bool        { return a.isNull }
