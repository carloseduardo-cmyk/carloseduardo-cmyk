package tetris

import "slices"

// Ritmo controla quantos ticks cada fase da animação dura.
type Ritmo struct {
	Nascimento int // linha em que a peça aparece (negativa: acima do poço)
	Piscar     int // ticks piscando antes de uma linha cheia sumir
	Pausa      int // ticks entre uma peça e a próxima
	Final      int // ticks piscando o que sobrou no fim da partida
	Espera     int // ticks com o poço vazio antes de recomeçar
}

// RitmoPadrao é o ritmo usado no README.
var RitmoPadrao = Ritmo{Nascimento: -2, Piscar: 6, Pausa: 1, Final: 8, Espera: 50}

// Posicao diz em que linha um bloco está a partir de Tick. Fora indica que o
// bloco saiu do poço (foi apagado ou a partida acabou).
type Posicao struct {
	Tick  int
	Linha int
	Fora  bool
}

// Brilho diz se o bloco está aceso a partir de Tick.
type Brilho struct {
	Tick  int
	Aceso bool
}

// Bloco é uma das quatro células de uma peça ao longo da partida.
type Bloco struct {
	Coluna int
	Peca   int // índice da jogada, usado para alternar o tom das peças
	Trilha []Posicao
	Brilho []Brilho
}

// Limpeza registra quando linhas cheias sumiram e quantas eram.
type Limpeza struct {
	Tick   int
	Linhas int
}

// Partida é a linha do tempo completa, pronta para virar animação.
type Partida struct {
	Blocos   []Bloco
	Limpezas []Limpeza
	Fim      int // tick em que o poço termina de esvaziar
	Ticks    int // duração total, incluindo a espera
}

type celula struct{ linha, coluna int }

// NovaPartida reproduz as jogadas tick a tick: cada peça desce uma linha por
// tick até pousar; linhas cheias piscam e somem, e o que está acima desce.
func NovaPartida(jogadas []Jogada, r Ritmo) Partida {
	var p Partida
	ocupadas := map[celula]int{} // célula do poço -> índice do bloco
	t := 0
	for i, j := range jogadas {
		primeiro := len(p.Blocos)
		for _, c := range j.Forma {
			p.Blocos = append(p.Blocos, Bloco{
				Coluna: j.Coluna + c.Coluna,
				Peca:   i,
				Brilho: []Brilho{{Tick: t, Aceso: true}},
			})
		}
		for l := r.Nascimento; l <= j.Linha; l++ {
			for k, c := range j.Forma {
				b := &p.Blocos[primeiro+k]
				b.Trilha = append(b.Trilha, Posicao{Tick: t, Linha: l + c.Linha})
			}
			t++
		}
		for k, c := range j.Forma {
			ocupadas[celula{j.Linha + c.Linha, j.Coluna + c.Coluna}] = primeiro + k
		}
		if len(j.Cheias) > 0 {
			for pos, b := range ocupadas {
				if slices.Contains(j.Cheias, pos.linha) {
					piscar(&p.Blocos[b], t, r.Piscar)
				}
			}
			t += r.Piscar
			ocupadas = apagar(p.Blocos, ocupadas, j.Cheias, t)
			p.Limpezas = append(p.Limpezas, Limpeza{Tick: t, Linhas: len(j.Cheias)})
		}
		t += r.Pausa
	}
	for _, b := range ocupadas {
		piscar(&p.Blocos[b], t, r.Final)
		p.Blocos[b].Trilha = append(p.Blocos[b].Trilha, Posicao{Tick: t + r.Final, Fora: true})
	}
	p.Fim = t + r.Final
	p.Ticks = p.Fim + r.Espera
	return p
}

// piscar alterna o bloco entre apagado e aceso por n ticks a partir de t.
func piscar(b *Bloco, t, n int) {
	for k := range n {
		b.Brilho = append(b.Brilho, Brilho{Tick: t + k, Aceso: k%2 == 1})
	}
}

// apagar tira do poço as linhas cheias no tick t e desce os blocos acima delas.
func apagar(blocos []Bloco, ocupadas map[celula]int, cheias []int, t int) map[celula]int {
	restantes := make(map[celula]int, len(ocupadas))
	for pos, b := range ocupadas {
		if slices.Contains(cheias, pos.linha) {
			blocos[b].Trilha = append(blocos[b].Trilha, Posicao{Tick: t, Fora: true})
			continue
		}
		desce := 0
		for _, c := range cheias {
			if c > pos.linha {
				desce++
			}
		}
		if desce > 0 {
			blocos[b].Trilha = append(blocos[b].Trilha, Posicao{Tick: t, Linha: pos.linha + desce})
		}
		restantes[celula{pos.linha + desce, pos.coluna}] = b
	}
	return restantes
}
