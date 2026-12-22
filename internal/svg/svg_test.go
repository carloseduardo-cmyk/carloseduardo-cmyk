package svg

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/calendario"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/conteudo"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/tetris"
)

func conteudoDeTeste() conteudo.Conteudo {
	return conteudo.Conteudo{
		Nome:       "P&D <TESTE>",
		Subtitulo:  "GO · JAVA",
		Ficha:      []conteudo.Linha{{Rotulo: "CLASS", Valor: "A & B"}},
		Missao:     conteudo.Missao{Rotulo: "SIDE QUEST", Valor: "RUST", Progresso: 2, Total: 5},
		Inventario: []conteudo.Item{{Icone: "go", Nome: "GO"}, {Icone: "react", Nome: "REACT"}},
		Legenda:    []string{"LINHA 1"},
	}
}

func calendarioDeTeste() calendario.Calendario {
	c := calendario.Calendario{Total: 42}
	for w := range 53 {
		var semana []calendario.Dia
		for d := range 7 {
			semana = append(semana, calendario.Dia{Data: "2026-01-01", Nivel: (w + d) % 5, DiaDaSemana: d})
		}
		c.Semanas = append(c.Semanas, semana)
	}
	return c
}

// Um SVG malformado vira imagem quebrada no README; todo painel precisa ser XML válido.
func TestPaineisGeramXMLValido(t *testing.T) {
	r, err := Novo(os.DirFS("../../recursos"))
	if err != nil {
		t.Fatal(err)
	}
	c := conteudoDeTeste()
	partida := tetris.NovaPartida(tetris.Jogar(rand.New(rand.NewPCG(11, 0)), 8, 16, 60), tetris.RitmoPadrao)
	paineis := map[string]func() ([]byte, error){
		"cabecalho":  func() ([]byte, error) { return r.Cabecalho(c, 1234, rand.New(rand.NewPCG(1, 0))) },
		"ficha":      func() ([]byte, error) { return r.Ficha(c) },
		"inventario": func() ([]byte, error) { return r.Inventario(c) },
		"tetris": func() ([]byte, error) {
			return r.Tetris(c, calendarioDeTeste(), partida, rand.New(rand.NewPCG(1, 0)))
		},
	}
	for nome, gerar := range paineis {
		t.Run(nome, func(t *testing.T) {
			dados, err := gerar()
			if err != nil {
				t.Fatal(err)
			}
			if err := xmlValido(dados); err != nil {
				t.Fatalf("XML inválido: %v", err)
			}
			if !bytes.HasPrefix(bytes.TrimSpace(dados), []byte("<svg")) {
				t.Error("saída não começa com <svg")
			}
		})
	}
}

func TestCabecalhoEscapaTexto(t *testing.T) {
	r, err := Novo(os.DirFS("../../recursos"))
	if err != nil {
		t.Fatal(err)
	}
	dados, err := r.Cabecalho(conteudoDeTeste(), 7, rand.New(rand.NewPCG(1, 0)))
	if err != nil {
		t.Fatal(err)
	}
	s := string(dados)
	if !strings.Contains(s, "P&amp;D &lt;TESTE&gt;") {
		t.Error("nome não foi escapado")
	}
	if !strings.Contains(s, "HI 000007") {
		t.Error("placar não aparece com seis dígitos")
	}
}

func TestIconeInexistente(t *testing.T) {
	r, err := Novo(os.DirFS("../../recursos"))
	if err != nil {
		t.Fatal(err)
	}
	c := conteudoDeTeste()
	c.Inventario = []conteudo.Item{{Icone: "nao-existe", Nome: "X"}}
	if _, err := r.Inventario(c); err == nil {
		t.Error("Inventario() aceitou um ícone que não existe")
	}
}

func xmlValido(dados []byte) error {
	d := xml.NewDecoder(bytes.NewReader(dados))
	for {
		if _, err := d.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}
