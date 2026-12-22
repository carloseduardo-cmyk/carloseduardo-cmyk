package svg

import (
	"fmt"
	"math/rand/v2"

	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/conteudo"
)

type ponto struct{ X, Y N }

// ---- Cabeçalho ----

// invasor é o sprite de 11x8 pixels dos dois lados do nome.
var invasor = [...]string{
	"00100000100", "00010001000", "00111111100", "01101110110",
	"11111111111", "10111111101", "10100000101", "00011011000",
}

type estrela struct {
	X, Y   int
	Atraso N
}

type pacote struct {
	Y               int
	Tom             string
	Duracao, Atraso N
}

// Cabecalho desenha o painel do nome, com o placar de contribuições.
func (r *Renderizador) Cabecalho(c conteudo.Conteudo, contribuicoes int, rng *rand.Rand) ([]byte, error) {
	p, err := r.painel(400, "cabecalho.css")
	if err != nil {
		return nil, err
	}
	estrelas := make([]estrela, 40)
	for i := range estrelas {
		estrelas[i] = estrela{X: 30 + rng.IntN(Largura-60), Y: 30 + rng.IntN(180), Atraso: arredondar(-0.2 - rng.Float64()*2.8)}
	}
	var pacotes []pacote
	for faixa, y := range []int{250, 290, 330} {
		duracao := 6 + 1.5*float64(faixa)
		for k := range 6 {
			tom := "mid"
			if (faixa+k)%2 == 1 {
				tom = "hi"
			}
			pacotes = append(pacotes, pacote{Y: y - 7, Tom: tom, Duracao: arredondar(duracao), Atraso: arredondar(-float64(k) * duracao / 6)})
		}
	}
	return r.executar("cabecalho", struct {
		Painel          Painel
		Nome, Subtitulo string
		Placar          string
		Estrelas        []estrela
		Invasores       [][]ponto
		Trilhos         []int
		Pacotes         []pacote
		YAviso          int
	}{
		Painel: p, Nome: c.Nome, Subtitulo: c.Subtitulo, Placar: fmt.Sprintf("%06d", contribuicoes),
		Estrelas: estrelas, Invasores: [][]ponto{sprite(80, 112), sprite(Largura-146, 112)},
		Trilhos: []int{250, 290, 330}, Pacotes: pacotes, YAviso: 360,
	})
}

func sprite(x0, y0 int) []ponto {
	var pixels []ponto
	for y, linha := range invasor {
		for x, ch := range linha {
			if ch == '1' {
				pixels = append(pixels, ponto{X: N(x0 + 6*x), Y: N(y0 + 6*y)})
			}
		}
	}
	return pixels
}

// ---- Ficha do jogador ----

type linhaFicha struct {
	Rotulo, Valor string
	Y, YValor     int
}

type barra struct {
	X, Y  int
	Cheia bool
}

// Ficha desenha o "PLAYER SELECT" com o retrato pixelado.
func (r *Renderizador) Ficha(c conteudo.Conteudo) ([]byte, error) {
	p, err := r.painel(340, "ficha.css")
	if err != nil {
		return nil, err
	}
	retrato, err := r.retrato()
	if err != nil {
		return nil, err
	}
	const topo, passo = 104, 30
	linhas := make([]linhaFicha, len(c.Ficha))
	for i, l := range c.Ficha {
		linhas[i] = linhaFicha{Rotulo: l.Rotulo, Valor: l.Valor, Y: topo + i*passo, YValor: topo + i*passo + 1}
	}
	yMissao := topo + len(c.Ficha)*passo
	barras := make([]barra, c.Missao.Total)
	for i := range barras {
		barras[i] = barra{X: 640 + 22*i, Y: yMissao - 17, Cheia: i < c.Missao.Progresso}
	}
	type missao struct {
		Rotulo, Valor string
		Y, YValor     int
		Barras        []barra
		XCarregando   int
	}
	return r.executar("ficha", struct {
		Painel  Painel
		Titulo  Titulo
		Retrato string
		Linhas  []linhaFicha
		Missao  missao
	}{
		Painel: p, Titulo: novoTitulo("PLAYER SELECT", ""), Retrato: retrato, Linhas: linhas,
		Missao: missao{
			Rotulo: c.Missao.Rotulo, Valor: c.Missao.Valor, Y: yMissao, YValor: yMissao + 1,
			Barras: barras, XCarregando: 640 + 22*c.Missao.Total + 14,
		},
	})
}

// ---- Inventário ----

type item struct {
	Nome                                   string
	Desenho                                string
	X, Y, XIcone, YIcone, XRotulo, YRotulo N
	Atraso                                 N
}

// Inventario desenha as ferramentas em caixas, dez por linha.
func (r *Renderizador) Inventario(c conteudo.Conteudo) ([]byte, error) {
	const porLinha, lado, vao, topo, rotulo = 10, 96, 14, 92, 34
	linhas := (len(c.Inventario) + porLinha - 1) / porLinha
	p, err := r.painel(topo+linhas*(lado+rotulo+vao)+30, "inventario.css")
	if err != nil {
		return nil, err
	}
	x0 := float64(Largura-(porLinha*lado+(porLinha-1)*vao)) / 2
	itens := make([]item, len(c.Inventario))
	for i, it := range c.Inventario {
		desenho, err := r.icone(it.Icone)
		if err != nil {
			return nil, err
		}
		x := x0 + float64(i%porLinha*(lado+vao))
		y := float64(topo + i/porLinha*(lado+rotulo+vao))
		itens[i] = item{
			Nome: it.Nome, Desenho: desenho,
			X: arredondar(x), Y: N(y), XIcone: arredondar(x + 24), YIcone: N(y + 24),
			XRotulo: arredondar(x + lado/2), YRotulo: N(y + lado + 24),
			Atraso: arredondar(-float64(i) * 0.37),
		}
	}
	canto := fmt.Sprintf("ITEMS %02d/%02d", len(itens), len(itens))
	return r.executar("inventario", struct {
		Painel Painel
		Titulo Titulo
		Itens  []item
		Lado   int
	}{Painel: p, Titulo: novoTitulo("INVENTORY", canto), Itens: itens, Lado: lado})
}
