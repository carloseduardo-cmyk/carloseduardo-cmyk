// Package tetris simula a partida do painel "DATA TETRIS": escolhe onde cada
// peça cai com uma heurística simples e monta a linha do tempo da animação.
// Não sabe nada de SVG; quem desenha é o pacote svg.
package tetris

import (
	"cmp"
	"slices"
)

// Celula é uma posição relativa dentro de uma peça (Linha cresce para baixo).
type Celula struct {
	Linha, Coluna int
}

// Forma é uma rotação de peça normalizada: começa em (0,0) e vem ordenada.
type Forma []Celula

// Largura é o número de colunas ocupadas pela forma.
func (f Forma) Largura() int {
	return slices.MaxFunc(f, func(a, b Celula) int { return cmp.Compare(a.Coluna, b.Coluna) }).Coluna + 1
}

// tetraminos são as sete peças clássicas em uma das rotações.
var tetraminos = [...][]Celula{
	{{0, 0}, {0, 1}, {0, 2}, {0, 3}}, // I
	{{0, 0}, {0, 1}, {1, 0}, {1, 1}}, // O
	{{0, 0}, {0, 1}, {0, 2}, {1, 1}}, // T
	{{0, 1}, {0, 2}, {1, 0}, {1, 1}}, // S
	{{0, 0}, {0, 1}, {1, 1}, {1, 2}}, // Z
	{{0, 0}, {1, 0}, {1, 1}, {1, 2}}, // J
	{{0, 2}, {1, 0}, {1, 1}, {1, 2}}, // L
}

// rotacoes devolve as rotações distintas de uma peça (1, 2 ou 4).
func rotacoes(celulas []Celula) []Forma {
	var formas []Forma
	atual := slices.Clone(celulas)
	for range 4 {
		f := normalizar(atual)
		if !slices.ContainsFunc(formas, func(g Forma) bool { return slices.Equal(f, g) }) {
			formas = append(formas, f)
		}
		for i, c := range atual {
			atual[i] = Celula{Linha: c.Coluna, Coluna: -c.Linha}
		}
	}
	return formas
}

func normalizar(celulas []Celula) Forma {
	minL := slices.MinFunc(celulas, func(a, b Celula) int { return cmp.Compare(a.Linha, b.Linha) }).Linha
	minC := slices.MinFunc(celulas, func(a, b Celula) int { return cmp.Compare(a.Coluna, b.Coluna) }).Coluna
	f := make(Forma, len(celulas))
	for i, c := range celulas {
		f[i] = Celula{Linha: c.Linha - minL, Coluna: c.Coluna - minC}
	}
	slices.SortFunc(f, func(a, b Celula) int {
		return cmp.Or(cmp.Compare(a.Linha, b.Linha), cmp.Compare(a.Coluna, b.Coluna))
	})
	return f
}
