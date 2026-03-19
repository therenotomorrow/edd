package email

import (
	"encoding/json"
	"fmt"
)

var Zero = Email{value: ""}

type Email struct {
	value string
}

func (e Email) Value() string {
	return e.value
}

func (e Email) String() string {
	return fmt.Sprintf("Email(%v)", e.value)
}

func (e Email) MarshalJSON() ([]byte, error) {
	return []byte(`"` + e.value + `"`), nil
}

//goland:noinspection GoMixedReceiverTypes
func (e *Email) UnmarshalJSON(b []byte) error {
	var val string

	err := json.Unmarshal(b, &val)
	if err != nil {
		return ErrUnmarshalEmail.Because(err)
	}

	*e, err = Parse(val)
	if err != nil {
		return ErrUnmarshalEmail.Because(err)
	}

	return nil
}

func Conv(email string) Email {
	val, err := Parse(email)
	if err != nil {
		panic(err)
	}

	return val
}

func Parse(raw string) (Email, error) {
	valid, err := validator.Validate(raw)

	switch {
	case err != nil:
		return Zero, ErrParseEmail.Because(err)
	case !valid:
		return Zero, ErrInvalidEmail
	}

	return Email{value: raw}, nil
}
