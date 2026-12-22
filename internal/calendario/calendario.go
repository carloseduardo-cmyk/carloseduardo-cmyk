// Package calendario busca o calendário de contribuições do último ano na API
// GraphQL do GitHub. Com "Private contributions" ligado no perfil, os
// repositórios privados entram na contagem, sem nome.
package calendario

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
)

// Dia é um quadrado do calendário.
type Dia struct {
	Data          string
	Contribuicoes int
	Nivel         int // 0 (nenhuma) a 4 (quartil mais alto), como o GitHub pinta o gráfico
	DiaDaSemana   int // 0 = domingo
}

// Calendario tem as semanas na ordem do gráfico, da mais antiga para a atual.
type Calendario struct {
	Total   int
	Semanas [][]Dia
}

// Ano é o ano da semana mais recente.
func (c Calendario) Ano() string {
	if len(c.Semanas) == 0 || len(c.Semanas[len(c.Semanas)-1]) == 0 {
		return ""
	}
	data := c.Semanas[len(c.Semanas)-1][0].Data
	return data[:min(4, len(data))]
}

const consulta = `query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks { contributionDays { date contributionCount contributionLevel weekday } }
      }
    }
  }
}`

var niveis = map[string]int{
	"NONE": 0, "FIRST_QUARTILE": 1, "SECOND_QUARTILE": 2, "THIRD_QUARTILE": 3, "FOURTH_QUARTILE": 4,
}

type resposta struct {
	Data struct {
		User *struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					TotalContributions int `json:"totalContributions"`
					Weeks              []struct {
						ContributionDays []struct {
							Date              string `json:"date"`
							ContributionCount int    `json:"contributionCount"`
							ContributionLevel string `json:"contributionLevel"`
							Weekday           int    `json:"weekday"`
						} `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
		} `json:"user"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// Decodificar lê uma resposta da API GraphQL (também serve para um arquivo salvo).
func Decodificar(r io.Reader) (Calendario, error) {
	var resp resposta
	if err := json.UnmarshalRead(r, &resp); err != nil {
		return Calendario{}, fmt.Errorf("calendario: resposta inválida: %w", err)
	}
	if len(resp.Errors) > 0 {
		return Calendario{}, fmt.Errorf("calendario: a API respondeu com erro: %s", resp.Errors[0].Message)
	}
	if resp.Data.User == nil {
		return Calendario{}, fmt.Errorf("calendario: usuário não encontrado")
	}
	cal := resp.Data.User.ContributionsCollection.ContributionCalendar
	c := Calendario{Total: cal.TotalContributions, Semanas: make([][]Dia, len(cal.Weeks))}
	for i, w := range cal.Weeks {
		for _, d := range w.ContributionDays {
			nivel, ok := niveis[d.ContributionLevel]
			if !ok {
				return Calendario{}, fmt.Errorf("calendario: nível desconhecido %q em %s", d.ContributionLevel, d.Date)
			}
			c.Semanas[i] = append(c.Semanas[i], Dia{
				Data: d.Date, Contribuicoes: d.ContributionCount, Nivel: nivel, DiaDaSemana: d.Weekday,
			})
		}
	}
	return c, nil
}

// Buscar consulta a API GraphQL do GitHub com o token dado.
func Buscar(ctx context.Context, cli *http.Client, token, login string) (Calendario, error) {
	corpo, err := json.Marshal(map[string]any{"query": consulta, "variables": map[string]string{"login": login}})
	if err != nil {
		return Calendario{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.github.com/graphql", bytes.NewReader(corpo))
	if err != nil {
		return Calendario{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := cli.Do(req)
	if err != nil {
		return Calendario{}, fmt.Errorf("calendario: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		trecho, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return Calendario{}, fmt.Errorf("calendario: HTTP %d: %s", resp.StatusCode, trecho)
	}
	return Decodificar(resp.Body)
}
