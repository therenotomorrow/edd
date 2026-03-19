package cash

const (
	CurrencyUnknown Currency = "unknown"

	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyRUB Currency = "RUB"
	CurrencyGBP Currency = "GBP"
)

var currencies = map[string]Currency{
	"USD": CurrencyUSD,
	"EUR": CurrencyEUR,
	"RUB": CurrencyRUB,
	"GBP": CurrencyGBP,
}

type Currency string

func NewCurrency(raw string) Currency {
	currency, ok := currencies[raw]
	if !ok {
		return CurrencyUnknown
	}

	return currency
}

func (c Currency) String() string {
	return string(c)
}

func (c Currency) IsUnknown() bool {
	return c == CurrencyUnknown
}
