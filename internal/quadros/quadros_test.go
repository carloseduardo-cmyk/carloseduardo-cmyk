package quadros

import "testing"

func TestDiscreta(t *testing.T) {
	casos := []struct {
		nome    string
		quadros []Quadro
		total   int
		quer    Animacao
	}{
		{
			nome:    "ordena por tick",
			quadros: []Quadro{{Tick: 50, Valor: "1"}, {Tick: 0, Valor: "0"}},
			total:   100,
			quer:    Animacao{Tempos: "0.00000;0.50000", Valores: "0;1"},
		},
		{
			nome:    "no mesmo tick vale o último",
			quadros: []Quadro{{Tick: 0, Valor: "0"}, {Tick: 10, Valor: "1"}, {Tick: 10, Valor: "2"}},
			total:   20,
			quer:    Animacao{Tempos: "0.00000;0.50000", Valores: "0;2"},
		},
		{
			nome:    "descarta valor repetido",
			quadros: []Quadro{{Tick: 0, Valor: "a"}, {Tick: 5, Valor: "a"}, {Tick: 8, Valor: "b"}},
			total:   10,
			quer:    Animacao{Tempos: "0.00000;0.80000", Valores: "a;b"},
		},
		{
			nome:    "substituição que volta ao valor anterior some",
			quadros: []Quadro{{Tick: 0, Valor: "a"}, {Tick: 4, Valor: "b"}, {Tick: 4, Valor: "a"}, {Tick: 6, Valor: "c"}},
			total:   10,
			quer:    Animacao{Tempos: "0.00000;0.60000", Valores: "a;c"},
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := Discreta(c.quadros, c.total)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.quer {
				t.Errorf("Discreta() = %+v, quer %+v", got, c.quer)
			}
		})
	}
}

func TestDiscretaRejeita(t *testing.T) {
	casos := []struct {
		nome    string
		quadros []Quadro
		total   int
	}{
		{"sem quadro no tick 0", []Quadro{{Tick: 3, Valor: "1"}}, 10},
		{"tick depois do total", []Quadro{{Tick: 0, Valor: "0"}, {Tick: 11, Valor: "1"}}, 10},
		{"tick negativo", []Quadro{{Tick: -1, Valor: "0"}}, 10},
		{"total zero", []Quadro{{Tick: 0, Valor: "0"}}, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if _, err := Discreta(c.quadros, c.total); err == nil {
				t.Error("Discreta() não devolveu erro")
			}
		})
	}
}
