// Package quadros converte uma linha do tempo medida em ticks nos atributos
// keyTimes/values de uma animação SMIL discreta (<animate calcMode="discrete">).
//
// SVG carregado como <img> não executa script; SMIL e CSS são as únicas formas
// de animar o README, e esta é a ponte entre a simulação e o SMIL.
package quadros

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Quadro diz que, a partir de Tick, o atributo animado vale Valor.
type Quadro struct {
	Tick  int
	Valor string
}

// Animacao guarda os atributos keyTimes e values prontos para o SVG.
type Animacao struct {
	Tempos  string
	Valores string
}

// Discreta ordena os quadros, mantém o último quando dois caem no mesmo tick
// e descarta os que repetem o valor anterior. O primeiro quadro precisa estar
// no tick 0 e nenhum pode passar de total.
func Discreta(qs []Quadro, total int) (Animacao, error) {
	if total <= 0 {
		return Animacao{}, fmt.Errorf("quadros: total de ticks inválido: %d", total)
	}
	ordenados := slices.Clone(qs)
	slices.SortStableFunc(ordenados, func(a, b Quadro) int { return cmp.Compare(a.Tick, b.Tick) })

	var limpos []Quadro
	for _, q := range ordenados {
		if q.Tick < 0 || q.Tick > total {
			return Animacao{}, fmt.Errorf("quadros: tick %d fora de [0, %d]", q.Tick, total)
		}
		if n := len(limpos); n > 0 && limpos[n-1].Tick == q.Tick {
			limpos[n-1] = q
			if n > 1 && limpos[n-2].Valor == q.Valor {
				limpos = limpos[:n-1]
			}
			continue
		}
		if n := len(limpos); n > 0 && limpos[n-1].Valor == q.Valor {
			continue
		}
		limpos = append(limpos, q)
	}
	if len(limpos) == 0 || limpos[0].Tick != 0 {
		return Animacao{}, fmt.Errorf("quadros: a animação precisa de um quadro no tick 0")
	}

	tempos := make([]string, len(limpos))
	valores := make([]string, len(limpos))
	for i, q := range limpos {
		tempos[i] = strconv.FormatFloat(float64(q.Tick)/float64(total), 'f', 5, 64)
		valores[i] = q.Valor
	}
	return Animacao{Tempos: strings.Join(tempos, ";"), Valores: strings.Join(valores, ";")}, nil
}
