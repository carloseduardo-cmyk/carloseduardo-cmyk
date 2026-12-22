// Comando perfil gera as imagens do README a partir do conteudo.json, dos
// recursos e do calendário de contribuições do GitHub.
//
//	go run ./cmd/perfil                       # busca o calendário (precisa de GITHUB_TOKEN)
//	go run ./cmd/perfil -calendario cal.json  # usa uma resposta da API salva, sem rede
package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/calendario"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/conteudo"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/svg"
	"github.com/carloseduardo-cmyk/carloseduardo-cmyk/internal/tetris"
)

// Sementes fixas: a mesma entrada gera sempre as mesmas imagens, e o commit
// diário só aparece quando os números mudam.
const (
	sementeCena   = 7
	sementeTetris = 11
)

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "perfil:", err)
		os.Exit(1)
	}
}

func executar() error {
	caminhoConteudo := flag.String("conteudo", "conteudo.json", "textos e listas das imagens")
	recursos := flag.String("recursos", "recursos", "pasta com fontes/, icones/ e retrato.png")
	saida := flag.String("saida", "assets", "pasta onde gravar os SVGs")
	arquivoCalendario := flag.String("calendario", "", "resposta da API GraphQL salva em arquivo (opcional)")
	login := flag.String("login", cmp.Or(os.Getenv("GITHUB_REPOSITORY_OWNER"), "carloseduardo-cmyk"), "usuário do GitHub")
	flag.Parse()

	c, err := conteudo.Ler(*caminhoConteudo)
	if err != nil {
		return err
	}
	cal, err := carregarCalendario(*arquivoCalendario, *login)
	if err != nil {
		return err
	}
	r, err := svg.Novo(os.DirFS(*recursos))
	if err != nil {
		return err
	}

	cena := rand.New(rand.NewPCG(sementeCena, 0))
	partida := tetris.NovaPartida(tetris.Jogar(rand.New(rand.NewPCG(sementeTetris, 0)), 8, 16, 60), tetris.RitmoPadrao)

	imagens := []struct {
		arquivo string
		gerar   func() ([]byte, error)
	}{
		{"cabecalho.svg", func() ([]byte, error) { return r.Cabecalho(c, cal.Total, cena) }},
		{"ficha.svg", func() ([]byte, error) { return r.Ficha(c) }},
		{"inventario.svg", func() ([]byte, error) { return r.Inventario(c) }},
		{"tetris.svg", func() ([]byte, error) { return r.Tetris(c, cal, partida, cena) }},
	}
	if err := os.MkdirAll(*saida, 0o755); err != nil {
		return err
	}
	for _, img := range imagens {
		dados, err := img.gerar()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*saida, img.arquivo), dados, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func carregarCalendario(arquivo, login string) (calendario.Calendario, error) {
	if arquivo != "" {
		f, err := os.Open(arquivo)
		if err != nil {
			return calendario.Calendario{}, err
		}
		defer f.Close()
		return calendario.Decodificar(f)
	}
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return calendario.Calendario{}, fmt.Errorf("defina GITHUB_TOKEN ou passe -calendario")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	return calendario.Buscar(ctx, http.DefaultClient, token, login)
}
