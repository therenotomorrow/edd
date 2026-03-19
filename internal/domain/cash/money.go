package cash

var Zero = Money{Amount: "", Currency: ""}

type Money struct {
	Amount   string   `json:"amount"`
	Currency Currency `json:"currency"`
}

func (m Money) String() string {
	return m.Amount + " " + m.Currency.String()
}

func New(amount, currency string) Money {
	return Money{
		Amount:   amount,
		Currency: NewCurrency(currency),
	}
}
