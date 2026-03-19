package validate

type Email struct{}

func New() Email {
	return Email{}
}

func (g Email) Validate(raw string) (bool, error) {
	err := Var(raw, "email")
	if err != nil {
		return false, err
	}

	return true, nil
}
