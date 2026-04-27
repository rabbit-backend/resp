package common

type Collector interface {
	Collect(ch byte) // collects each byte one by one
	Value() *RespValue
}
