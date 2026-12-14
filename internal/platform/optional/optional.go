package optional

import "encoding/json"

type Optional[T any] struct {
	Value *T
	IsSet bool
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.IsSet = true

	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	o.Value = &v
	return nil
}

func (o Optional[T]) ValueOr(fallback T) T {
	if o.IsSet && o.Value != nil {
		return *o.Value
	}
	return fallback
}

func (o Optional[T]) IsPresent() bool {
	return o.IsSet && o.Value != nil
}
