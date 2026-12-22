package tetris

import (
	"math/rand/v2"
	"slices"
	"testing"
)

const largura, altura = 8, 16

func jogar(semente uint64) []Jogada {
	return Jogar(rand.New(rand.NewPCG(semente, 0)), largura, altura, 60)
}

func TestRotacoes(t *testing.T) {
	quer := []int{2, 1, 4, 2, 2, 4, 4} // I, O, T, S, Z, J, L
	for i, peca := range tetraminos {
		if got := len(rotacoes(peca)); got != quer[i] {
			t.Errorf("peça %d: %d rotações, quer %d", i, got, quer[i])
		}
	}
}

// Refaz as jogadas num poço novo e confere que cada peça cabia onde pousou,
// que estava apoiada e que as linhas marcadas como cheias estavam mesmo cheias.
func TestJogarProduzJogadasValidas(t *testing.T) {
	for _, semente := range []uint64{1, 11, 42} {
		jogadas := jogar(semente)
		if len(jogadas) == 0 {
			t.Fatalf("semente %d: nenhuma jogada", semente)
		}
		p := novoPoco(largura, altura)
		fechadas := 0
		for i, j := range jogadas {
			if !p.livre(j.Forma, j.Coluna, j.Linha) {
				t.Fatalf("semente %d, jogada %d: peça sobreposta ou fora do poço", semente, i)
			}
			if p.livre(j.Forma, j.Coluna, j.Linha+1) {
				t.Fatalf("semente %d, jogada %d: peça parou no ar", semente, i)
			}
			p.fixar(j.Forma, j.Coluna, j.Linha)
			if got := p.cheias(); !slices.Equal(got, j.Cheias) {
				t.Fatalf("semente %d, jogada %d: cheias %v, jogada diz %v", semente, i, got, j.Cheias)
			}
			p.apagar(j.Cheias)
			fechadas += len(j.Cheias)
		}
		if fechadas == 0 {
			t.Errorf("semente %d: a partida não fechou nenhuma linha", semente)
		}
	}
}

func TestJogarDeterministico(t *testing.T) {
	a, b := jogar(11), jogar(11)
	if len(a) != len(b) {
		t.Fatalf("mesma semente, %d e %d jogadas", len(a), len(b))
	}
	for i := range a {
		if !slices.Equal(a[i].Forma, b[i].Forma) || a[i].Coluna != b[i].Coluna || a[i].Linha != b[i].Linha {
			t.Fatalf("mesma semente, jogada %d diferente", i)
		}
	}
}

func TestNovaPartida(t *testing.T) {
	jogadas := jogar(11)
	p := NovaPartida(jogadas, RitmoPadrao)

	if got := len(p.Blocos); got != 4*len(jogadas) {
		t.Fatalf("%d blocos, quer %d", got, 4*len(jogadas))
	}
	linhas := 0
	for _, j := range jogadas {
		linhas += len(j.Cheias)
	}
	somadas := 0
	for _, l := range p.Limpezas {
		somadas += l.Linhas
	}
	if somadas != linhas {
		t.Errorf("limpezas somam %d linhas, jogadas fecharam %d", somadas, linhas)
	}
	if p.Ticks != p.Fim+RitmoPadrao.Espera {
		t.Errorf("Ticks = %d, quer Fim+Espera = %d", p.Ticks, p.Fim+RitmoPadrao.Espera)
	}

	for i, b := range p.Blocos {
		if len(b.Trilha) == 0 {
			t.Fatalf("bloco %d sem trilha", i)
		}
		for k := 1; k < len(b.Trilha); k++ {
			if b.Trilha[k].Tick < b.Trilha[k-1].Tick {
				t.Fatalf("bloco %d: trilha volta no tempo em %d", i, k)
			}
		}
		ultimo := b.Trilha[len(b.Trilha)-1]
		if !ultimo.Fora {
			t.Errorf("bloco %d termina a partida dentro do poço", i)
		}
		if ultimo.Tick > p.Fim {
			t.Errorf("bloco %d sai do poço no tick %d, depois do fim (%d)", i, ultimo.Tick, p.Fim)
		}
	}
}
