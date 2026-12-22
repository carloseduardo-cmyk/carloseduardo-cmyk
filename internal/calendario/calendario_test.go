package calendario

import (
	"strings"
	"testing"
)

const respostaValida = `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{
  "totalContributions": 7,
  "weeks": [
    {"contributionDays": [
      {"date":"2025-12-21","contributionCount":0,"contributionLevel":"NONE","weekday":0},
      {"date":"2025-12-22","contributionCount":5,"contributionLevel":"FOURTH_QUARTILE","weekday":1}
    ]},
    {"contributionDays": [
      {"date":"2026-12-20","contributionCount":2,"contributionLevel":"SECOND_QUARTILE","weekday":0}
    ]}
  ]}}}}}`

func TestDecodificar(t *testing.T) {
	c, err := Decodificar(strings.NewReader(respostaValida))
	if err != nil {
		t.Fatal(err)
	}
	if c.Total != 7 || len(c.Semanas) != 2 {
		t.Fatalf("Total=%d semanas=%d, quer 7 e 2", c.Total, len(c.Semanas))
	}
	if got := c.Semanas[0][1]; got != (Dia{Data: "2025-12-22", Contribuicoes: 5, Nivel: 4, DiaDaSemana: 1}) {
		t.Errorf("dia = %+v", got)
	}
	if got := c.Ano(); got != "2026" {
		t.Errorf("Ano() = %q, quer 2026", got)
	}
}

func TestDecodificarRejeita(t *testing.T) {
	casos := map[string]string{
		"erro da API":         `{"errors":[{"message":"Bad credentials"}]}`,
		"usuário inexistente": `{"data":{"user":null}}`,
		"nível desconhecido":  strings.Replace(respostaValida, "SECOND_QUARTILE", "FIFTH_QUARTILE", 1),
		"JSON quebrado":       `{"data":`,
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			if _, err := Decodificar(strings.NewReader(corpo)); err == nil {
				t.Error("Decodificar() não devolveu erro")
			}
		})
	}
}
