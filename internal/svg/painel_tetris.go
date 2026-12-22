package svg

import (
	"fmt"
	"math/rand/v2"
	"strconv"

	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/calendario"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/conteudo"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/quadros"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/tetris"
)

// SegundosPorTick define a velocidade da partida na tela.
const SegundosPorTick = 0.055

// Geometria do painel: poço de 8x16 blocos à esquerda, tabela à direita.
const (
	colunasPoco, linhasPoco, ladoBloco = 8, 16, 20
	xPoco, yPoco                       = 300, 96
	xTabela, yTabela                   = 600, 150
	ladoCelula, vaoCelula              = 8, 2
	foraDaTela                         = -100
)

type animacao struct {
	Atributo, Tempos, Valores, Duracao string
}

type bloco struct {
	X         N
	Tom       string
	Y, Brilho animacao
}

type gota struct {
	X, L, A         int
	Tom             string
	Duracao, Atraso N
}

type linhaPoco struct{ X1, X2, Y int }

type celula struct {
	X, Y  int
	Nivel int
}

type colunaTabela struct {
	Opacidade int
	Revelar   *animacao
	Celulas   []celula
}

type contador struct {
	Linhas  string
	Mostrar animacao
}

// Tetris desenha o "DATA TETRIS": a partida simulada enche a tabela de contribuições.
func (r *Renderizador) Tetris(c conteudo.Conteudo, cal calendario.Calendario, p tetris.Partida, rng *rand.Rand) ([]byte, error) {
	painel, err := r.painel(yPoco+linhasPoco*ladoBloco+64, "tetris.css")
	if err != nil {
		return nil, err
	}
	anim := animador{total: p.Ticks, duracao: strconv.FormatFloat(float64(p.Ticks)*SegundosPorTick, 'f', 2, 64) + "s"}

	blocos := make([]bloco, len(p.Blocos))
	for i, b := range p.Blocos {
		ys := []quadros.Quadro{{Tick: 0, Valor: strconv.Itoa(foraDaTela)}}
		for _, pos := range b.Trilha {
			y := foraDaTela
			if !pos.Fora && pos.Linha >= 0 {
				y = yPoco + pos.Linha*ladoBloco
			}
			ys = append(ys, quadros.Quadro{Tick: pos.Tick, Valor: strconv.Itoa(y)})
		}
		brilho := []quadros.Quadro{{Tick: 0, Valor: "0"}}
		for _, br := range b.Brilho {
			brilho = append(brilho, quadros.Quadro{Tick: br.Tick, Valor: opacidade(br.Aceso)})
		}
		if blocos[i].Y, err = anim.discreta("y", ys); err != nil {
			return nil, err
		}
		if blocos[i].Brilho, err = anim.discreta("opacity", brilho); err != nil {
			return nil, err
		}
		blocos[i].X = N(xPoco + b.Coluna*ladoBloco + 1)
		blocos[i].Tom = "tom-" + strconv.Itoa(b.Peca%2)
	}

	colunas, err := revelarTabela(cal, p, anim)
	if err != nil {
		return nil, err
	}
	contadores, err := contarLinhas(p, anim)
	if err != nil {
		return nil, err
	}

	var vagas []celula
	for w := range cal.Semanas {
		for d := range 7 {
			vagas = append(vagas, celula{X: xCelula(w), Y: yCelula(d)})
		}
	}
	var linhas []linhaPoco
	for i := 1; i < linhasPoco; i++ {
		linhas = append(linhas, linhaPoco{X1: xPoco, X2: xPoco + colunasPoco*ladoBloco, Y: yPoco + i*ladoBloco})
	}
	tons := []string{"hi", "mid", "dim"}
	gotas := make([]gota, 70)
	for i := range gotas {
		gotas[i] = gota{
			X: 60 + rng.IntN(181), L: []int{3, 4, 6}[rng.IntN(3)], A: []int{3, 4, 6, 10}[rng.IntN(4)],
			Tom:     tons[rng.IntN(len(tons))],
			Duracao: arredondar(1.2 + rng.Float64()*1.4), Atraso: arredondar(-rng.Float64() * 2.6),
		}
	}

	return r.executar("tetris", struct {
		Painel                                   Painel
		Titulo                                   Titulo
		Gotas                                    []gota
		Poco                                     Retangulo
		LinhasDoPoco                             []linhaPoco
		Blocos                                   []bloco
		LadoBloco, LadoCelula                    int
		XPoco, YRodapePoco, XSetaTabela, XTabela int
		Ano                                      string
		Vagas                                    []celula
		Colunas                                  []colunaTabela
		Contadores                               []contador
		Legenda                                  []string
		YLegenda                                 []int
	}{
		Painel: painel, Titulo: novoTitulo("DATA TETRIS", fmt.Sprintf("SCORE %06d", cal.Total)),
		Gotas:        gotas,
		Poco:         Retangulo{X: xPoco - 4, Y: yPoco - 4, L: colunasPoco*ladoBloco + 8, A: linhasPoco*ladoBloco + 8},
		LinhasDoPoco: linhas, Blocos: blocos, LadoBloco: ladoBloco - 2, LadoCelula: ladoCelula,
		XPoco: xPoco + colunasPoco*ladoBloco/2, YRodapePoco: yPoco + linhasPoco*ladoBloco + 32,
		XSetaTabela: xPoco + colunasPoco*ladoBloco + 30, XTabela: xTabela,
		Ano: cal.Ano(), Vagas: vagas, Colunas: colunas, Contadores: contadores,
		Legenda: c.Legenda, YLegenda: []int{300, 326, 352, 378},
	})
}

// revelarTabela liga as colunas da tabela aos poucos, uma fatia a cada limpeza,
// e apaga tudo na metade da espera antes de a partida recomeçar.
func revelarTabela(cal calendario.Calendario, p tetris.Partida, anim animador) ([]colunaTabela, error) {
	colunas := make([]colunaTabela, len(cal.Semanas))
	for w, semana := range cal.Semanas {
		for _, d := range semana {
			colunas[w].Celulas = append(colunas[w].Celulas, celula{X: xCelula(w), Y: yCelula(d.DiaDaSemana), Nivel: d.Nivel})
		}
		colunas[w].Opacidade = 1
	}
	if len(p.Limpezas) == 0 {
		return colunas, nil // sem limpezas, a tabela fica sempre visível
	}
	apagar := p.Fim + (p.Ticks-p.Fim)/2
	feitas := 0
	for k, l := range p.Limpezas {
		ate := (len(colunas)*(k+1) + len(p.Limpezas)/2) / len(p.Limpezas)
		for ; feitas < ate; feitas++ {
			a, err := anim.discreta("opacity", []quadros.Quadro{{Tick: 0, Valor: "0"}, {Tick: l.Tick, Valor: "1"}, {Tick: apagar, Valor: "0"}})
			if err != nil {
				return nil, err
			}
			colunas[feitas].Opacidade, colunas[feitas].Revelar = 0, &a
		}
	}
	return colunas, nil
}

// contarLinhas monta um texto "ROWS LOADED" por valor do contador, cada um visível no seu intervalo.
func contarLinhas(p tetris.Partida, anim animador) ([]contador, error) {
	marcas := []tetris.Limpeza{{Tick: 0}}
	soma := 0
	for _, l := range p.Limpezas {
		soma += l.Linhas
		marcas = append(marcas, tetris.Limpeza{Tick: l.Tick, Linhas: soma})
	}
	contadores := make([]contador, len(marcas))
	for i, m := range marcas {
		fim := p.Ticks
		if i+1 < len(marcas) {
			fim = marcas[i+1].Tick
		}
		qs := []quadros.Quadro{{Tick: 0, Valor: "0"}, {Tick: m.Tick, Valor: "1"}, {Tick: fim, Valor: "0"}}
		a, err := anim.discreta("opacity", qs)
		if err != nil {
			return nil, err
		}
		contadores[i] = contador{Linhas: fmt.Sprintf("%04d", m.Linhas), Mostrar: a}
	}
	return contadores, nil
}

func xCelula(semana int) int { return xTabela + semana*(ladoCelula+vaoCelula) }
func yCelula(dia int) int    { return yTabela + dia*(ladoCelula+vaoCelula) }

func opacidade(aceso bool) string {
	if aceso {
		return "1"
	}
	return "0"
}

// animador fixa a duração da partida para todas as animações do painel.
type animador struct {
	total   int
	duracao string
}

func (a animador) discreta(atributo string, qs []quadros.Quadro) (animacao, error) {
	d, err := quadros.Discreta(qs, a.total)
	if err != nil {
		return animacao{}, fmt.Errorf("svg: animação de %s: %w", atributo, err)
	}
	return animacao{Atributo: atributo, Tempos: d.Tempos, Valores: d.Valores, Duracao: a.duracao}, nil
}
