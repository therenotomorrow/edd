package uuid

import (
	"encoding/json"
	"fmt"
)

var Zero = UUID{value: ""}

type UUID struct {
	value string
}

func (u UUID) Value() string {
	return u.value
}

func (u UUID) String() string {
	return fmt.Sprintf("UUID(%s)", u.value)
}

func (u UUID) MarshalJSON() ([]byte, error) {
	return []byte(`"` + u.value + `"`), nil
}

//goland:noinspection GoMixedReceiverTypes
func (u *UUID) UnmarshalJSON(b []byte) error {
	var val string

	err := json.Unmarshal(b, &val)
	if err != nil {
		return ErrUnmarshalUUID.Because(err)
	}

	*u, err = Parse(val)
	if err != nil {
		return ErrUnmarshalUUID.Because(err)
	}

	return nil
}

func (u UUID) Equal(o UUID) bool {
	return u.value == o.value
}

func New() UUID {
	val, err := generator.Generate()
	if err != nil {
		panic(err)
	}

	return UUID{value: val}
}

func Conv(uuid string) UUID {
	val, err := Parse(uuid)
	if err != nil {
		panic(err)
	}

	return val
}

func Parse(raw string) (UUID, error) {
	valid, err := generator.Validate(raw)

	switch {
	case err != nil:
		return Zero, ErrParseUUID.Because(err)
	case !valid:
		return Zero, ErrInvalidUUID
	}

	return UUID{value: raw}, nil
}
