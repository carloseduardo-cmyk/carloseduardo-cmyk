// Package svg desenha os painéis do README. Cada painel é um modelo em
// modelos/ (markup) com uma folha em estilo/ (aparência); o código Go só
// calcula posições e monta os dados que os modelos consomem.
package svg

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
	"text/template"
)

//go:embed modelos/*.svg.tmpl
var modelos embed.FS

//go:embed estilo/*.css
var estilos embed.FS

// Largura de todos os painéis; o README os mostra com width="100%".
const Largura = 1200

// N é um número de coordenada impresso com no máximo duas casas.
type N float64

func (n N) String() string {
	return strconv.FormatFloat(float64(n), 'f', -1, 64)
}

func arredondar(v float64) N {
	return N(math.Round(v*100) / 100)
}

// Retangulo serve para molduras e para o poço.
type Retangulo struct {
	X, Y, L, A N
}

// Painel é o que o modelo "abrir" precisa: tamanho e CSS já montado.
type Painel struct {
	Largura, Altura int
	CSS             string
}

func (p Painel) Centro() N      { return N(p.Largura) / 2 }
func (p Painel) Direita() N     { return N(p.Largura - 52) }
func (p Painel) FimDoTrilho() N { return N(p.Largura - 24) }

func (p Painel) MolduraExterna() Retangulo {
	return Retangulo{X: 8, Y: 8, L: N(p.Largura - 16), A: N(p.Altura - 16)}
}

func (p Painel) MolduraInterna() Retangulo {
	return Retangulo{X: 18, Y: 18, L: N(p.Largura - 36), A: N(p.Altura - 36)}
}

// Titulo é o texto do canto superior esquerdo e, opcionalmente, um do direito.
type Titulo struct {
	Texto, Canto string
	XCanto       N
}

func novoTitulo(texto, canto string) Titulo {
	return Titulo{Texto: texto, Canto: canto, XCanto: N(Largura - 52)}
}

// Renderizador junta modelos, estilos e os recursos (fontes, ícones, retrato).
type Renderizador struct {
	modelos  *template.Template
	fontes   string
	recursos fs.FS
}

var fontes = []struct{ familia, arquivo string }{
	{"Press Start 2P", "fontes/PressStart2P.woff2"},
	{"VT323", "fontes/VT323.woff2"},
}

// Novo prepara o renderizador. recursos é a pasta com fontes/, icones/ e retrato.png.
func Novo(recursos fs.FS) (*Renderizador, error) {
	t, err := template.New("").Funcs(template.FuncMap{"x": escapar}).ParseFS(modelos, "modelos/*.svg.tmpl")
	if err != nil {
		return nil, fmt.Errorf("svg: modelos: %w", err)
	}
	// SVG em <img> não carrega arquivos externos, então as fontes vão embutidas no CSS.
	var css strings.Builder
	for _, f := range fontes {
		dados, err := fs.ReadFile(recursos, f.arquivo)
		if err != nil {
			return nil, fmt.Errorf("svg: fonte: %w", err)
		}
		fmt.Fprintf(&css, "@font-face { font-family: '%s'; src: url(data:font/woff2;base64,%s) format('woff2'); }\n",
			f.familia, base64.StdEncoding.EncodeToString(dados))
	}
	return &Renderizador{modelos: t, fontes: css.String(), recursos: recursos}, nil
}

// painel monta o CSS do painel: fontes, tema, base e a folha própria.
func (r *Renderizador) painel(altura int, folha string) (Painel, error) {
	var css strings.Builder
	css.WriteString(r.fontes)
	for _, nome := range []string{"tema.css", "base.css", folha} {
		dados, err := estilos.ReadFile("estilo/" + nome)
		if err != nil {
			return Painel{}, err
		}
		css.Write(dados)
	}
	return Painel{Largura: Largura, Altura: altura, CSS: css.String()}, nil
}

func (r *Renderizador) executar(modelo string, dados any) ([]byte, error) {
	var b bytes.Buffer
	if err := r.modelos.ExecuteTemplate(&b, modelo, dados); err != nil {
		return nil, fmt.Errorf("svg: %s: %w", modelo, err)
	}
	return b.Bytes(), nil
}

// icone lê o desenho (atributo d do <path>) de um ícone do Simple Icons.
func (r *Renderizador) icone(nome string) (string, error) {
	dados, err := fs.ReadFile(r.recursos, "icones/"+nome+".svg")
	if err != nil {
		return "", fmt.Errorf("svg: ícone: %w", err)
	}
	var doc struct {
		Path struct {
			D string `xml:"d,attr"`
		} `xml:"path"`
	}
	if err := xml.Unmarshal(dados, &doc); err != nil || doc.Path.D == "" {
		return "", fmt.Errorf("svg: ícone %s sem <path d>: %v", nome, err)
	}
	return doc.Path.D, nil
}

func (r *Renderizador) retrato() (string, error) {
	dados, err := fs.ReadFile(r.recursos, "retrato.png")
	if err != nil {
		return "", fmt.Errorf("svg: retrato: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(dados), nil
}

func escapar(s string) (string, error) {
	var b strings.Builder
	err := xml.EscapeText(&b, []byte(s))
	return b.String(), err
}
