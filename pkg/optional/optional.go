// Package optional membedakan tiga keadaan field JSON pada update parsial (PUT /reports/draft):
// tidak dikirim, dikirim null, atau dikirim dengan nilai.
package optional

import (
	"bytes"
	"encoding/json"
)

// Value[T] diisi oleh encoding/json. Set=false berarti key tidak ada di body.
type Value[T any] struct {
	Set   bool // key ada di JSON
	Null  bool // nilainya null
	Value T
}

// UnmarshalJSON hanya dipanggil bila key ada di JSON.
func (v *Value[T]) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Null = true
		var zero T
		v.Value = zero
		return nil
	}
	v.Null = false
	return json.Unmarshal(data, &v.Value)
}

// Ptr mengembalikan nil bila null, atau pointer ke nilai.
func (v Value[T]) Ptr() *T {
	if v.Null {
		return nil
	}
	val := v.Value
	return &val
}
