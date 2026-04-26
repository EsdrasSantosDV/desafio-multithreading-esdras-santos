package address

import "fmt"

type Source string

const (
	SourceBrasilAPI Source = "BrasilAPI"
	SourceViaCEP    Source = "ViaCEP"
)

type Address struct {
	CEP          string
	Street       string
	Complement   string
	Neighborhood string
	City         string
	State        string
}

func (a Address) HasLocation() bool {
	return a.CEP != "" && (a.Street != "" || a.Neighborhood != "" || a.City != "" || a.State != "")
}

func (a Address) Format(source Source) string {
	output := fmt.Sprintf(
		"API vencedora: %s\nCEP: %s\nLogradouro: %s\n",
		source,
		a.CEP,
		valueOrDash(a.Street),
	)

	if a.Complement != "" {
		output += fmt.Sprintf("Complemento: %s\n", a.Complement)
	}

	output += fmt.Sprintf(
		"Bairro: %s\nCidade: %s\nUF: %s",
		valueOrDash(a.Neighborhood),
		valueOrDash(a.City),
		valueOrDash(a.State),
	)

	return output
}

func valueOrDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
