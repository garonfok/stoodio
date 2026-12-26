package optional

import "encoding/json"

// Optional tells apart a JSON field that was left out (IsSet is false), one
// that was null (Value is nil) and one that has a value
type Optional[T any] struct {
	Value *T
	IsSet bool
}

func Of[T any](value T) Optional[T] {
	return Optional[T]{Value: &value, IsSet: true}
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.IsSet = true
	return json.Unmarshal(data, &o.Value)
}

// Check runs check if the field was sent. It treats null as an empty value
func (o Optional[T]) Check(check func(T) error) error {
	if !o.IsSet {
		return nil
	}
	var value T
	if o.Value != nil {
		value = *o.Value
	}
	return check(value)
}
