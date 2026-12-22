// Package conteudo lê o conteudo.json: os textos e listas que aparecem nas
// imagens do README. Mudar o que está escrito não exige mexer em código.
package conteudo

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
)

// Conteudo é o que as imagens mostram.
type Conteudo struct {
	Nome       string   `json:"nome"`
	Subtitulo  string   `json:"subtitulo"`
	Ficha      []Linha  `json:"ficha"`
	Missao     Missao   `json:"missao"`
	Inventario []Item   `json:"inventario"`
	Legenda    []string `json:"legenda"`
}

// Linha é um par rótulo/valor da ficha do jogador.
type Linha struct {
	Rotulo string `json:"rotulo"`
	Valor  string `json:"valor"`
}

// Missao é a linha "SIDE QUEST", com uma barra de progresso.
type Missao struct {
	Rotulo    string `json:"rotulo"`
	Valor     string `json:"valor"`
	Progresso int    `json:"progresso"`
	Total     int    `json:"total"`
}

// Item é uma ferramenta do inventário; Icone é o nome do arquivo em recursos/icones, sem .svg.
type Item struct {
	Icone string `json:"icone"`
	Nome  string `json:"nome"`
}

// Ler carrega e valida o arquivo. Campos desconhecidos são erro, para pegar erros de digitação.
func Ler(caminho string) (Conteudo, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return Conteudo{}, err
	}
	defer f.Close()
	var c Conteudo
	if err := json.UnmarshalRead(f, &c, json.RejectUnknownMembers(true)); err != nil {
		return Conteudo{}, fmt.Errorf("conteudo: %s: %w", caminho, err)
	}
	return c, c.validar()
}

func (c Conteudo) validar() error {
	var errs []error
	if c.Nome == "" {
		errs = append(errs, errors.New("nome vazio"))
	}
	if len(c.Ficha) == 0 {
		errs = append(errs, errors.New("ficha vazia"))
	}
	if len(c.Inventario) == 0 {
		errs = append(errs, errors.New("inventário vazio"))
	}
	if m := c.Missao; m.Total <= 0 || m.Progresso < 0 || m.Progresso > m.Total {
		errs = append(errs, fmt.Errorf("missão com progresso %d de %d", m.Progresso, m.Total))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("conteudo: %w", err)
	}
	return nil
}
