package tetris

import (
	"math/rand/v2"
	"slices"
)

// Jogada é uma peça já pousada no poço.
type Jogada struct {
	Forma  Forma
	Coluna int   // coluna da célula mais à esquerda
	Linha  int   // linha do topo da forma quando parou
	Cheias []int // linhas fechadas por esta peça, de cima para baixo
}

// Pesos da heurística de Yiyuan Lee: altura somada, linhas fechadas, buracos e irregularidade.
const (
	pesoAltura    = -0.51
	pesoLinhas    = 0.76
	pesoBuracos   = -0.36
	pesoIrregular = -0.18
)

type poco struct {
	largura, altura int
	celulas         [][]bool
}

func novoPoco(largura, altura int) *poco {
	p := &poco{largura: largura, altura: altura, celulas: make([][]bool, altura)}
	for i := range p.celulas {
		p.celulas[i] = make([]bool, largura)
	}
	return p
}

func (p *poco) clone() *poco {
	c := &poco{largura: p.largura, altura: p.altura, celulas: make([][]bool, p.altura)}
	for i, linha := range p.celulas {
		c.celulas[i] = slices.Clone(linha)
	}
	return c
}

// livre diz se a forma cabe com o topo na linha l; linhas acima do poço contam como livres.
func (p *poco) livre(f Forma, coluna, l int) bool {
	for _, c := range f {
		lin, col := l+c.Linha, coluna+c.Coluna
		if col < 0 || col >= p.largura || lin >= p.altura {
			return false
		}
		if lin >= 0 && p.celulas[lin][col] {
			return false
		}
	}
	return true
}

// pouso devolve a linha onde a forma para ao cair na coluna dada.
func (p *poco) pouso(f Forma, coluna int) int {
	l := -4
	for p.livre(f, coluna, l+1) {
		l++
	}
	return l
}

func (p *poco) fixar(f Forma, coluna, l int) {
	for _, c := range f {
		p.celulas[l+c.Linha][coluna+c.Coluna] = true
	}
}

func (p *poco) cheias() []int {
	var cheias []int
	for i, linha := range p.celulas {
		if !slices.Contains(linha, false) {
			cheias = append(cheias, i)
		}
	}
	return cheias
}

// apagar remove as linhas dadas e desce o que estava acima delas.
func (p *poco) apagar(linhas []int) {
	restantes := make([][]bool, 0, p.altura)
	for range linhas {
		restantes = append(restantes, make([]bool, p.largura))
	}
	for i, linha := range p.celulas {
		if !slices.Contains(linhas, i) {
			restantes = append(restantes, linha)
		}
	}
	p.celulas = restantes
}

func (p *poco) alturaDaColuna(col int) int {
	for i := range p.altura {
		if p.celulas[i][col] {
			return p.altura - i
		}
	}
	return 0
}

func (p *poco) nota(linhasFechadas int) float64 {
	soma, buracos, irregular := 0, 0, 0
	anterior := -1
	for col := range p.largura {
		h := p.alturaDaColuna(col)
		soma += h
		for i := p.altura - h; i < p.altura; i++ {
			if !p.celulas[i][col] {
				buracos++
			}
		}
		if anterior >= 0 {
			irregular += max(h-anterior, anterior-h)
		}
		anterior = h
	}
	return pesoAltura*float64(soma) + pesoLinhas*float64(linhasFechadas) +
		pesoBuracos*float64(buracos) + pesoIrregular*float64(irregular)
}

// Jogar sorteia até maxPecas peças e, para cada uma, escolhe a rotação e a
// coluna de melhor nota. Para antes se a pilha chegar perto do topo.
func Jogar(rng *rand.Rand, largura, altura, maxPecas int) []Jogada {
	p := novoPoco(largura, altura)
	var jogadas []Jogada
	for range maxPecas {
		peca := tetraminos[rng.IntN(len(tetraminos))]
		melhor, achou, nota := Jogada{}, false, 0.0
		for _, f := range rotacoes(peca) {
			for col := 0; col+f.Largura() <= largura; col++ {
				l := p.pouso(f, col)
				if l < 0 {
					continue // não cabe inteira no poço
				}
				teste := p.clone()
				teste.fixar(f, col, l)
				cheias := teste.cheias()
				teste.apagar(cheias)
				if n := teste.nota(len(cheias)); !achou || n > nota {
					melhor, achou, nota = Jogada{Forma: f, Coluna: col, Linha: l, Cheias: cheias}, true, n
				}
			}
		}
		if !achou {
			break
		}
		p.fixar(melhor.Forma, melhor.Coluna, melhor.Linha)
		p.apagar(melhor.Cheias)
		jogadas = append(jogadas, melhor)
		if slices.Max(alturas(p)) > altura-5 {
			break
		}
	}
	return jogadas
}

func alturas(p *poco) []int {
	hs := make([]int, p.largura)
	for col := range p.largura {
		hs[col] = p.alturaDaColuna(col)
	}
	return hs
}
