package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Ressalva: este agente só organiza agenda e carteirinha com as datas que
// você informa. Ele não orienta cuidado veterinário, não diagnostica e não
// indica vacina, remédio ou tratamento — quem faz isso é o veterinário.
const Ressalva = "Não orienta cuidado veterinário: só organiza agenda e as datas informadas na carteirinha. Diagnóstico e conduta são do veterinário."

const DataDemo = "2026-12-15"

type Pet struct {
	Nome    string `json:"nome"`
	Especie string `json:"especie"`
	Dono    string `json:"dono"`
}

type Agendamento struct {
	Pet     string  `json:"pet"`
	Servico string  `json:"servico"` // banho, tosa ou consulta
	Data    string  `json:"data"`    // AAAA-MM-DD
	Hora    string  `json:"hora"`    // HH:MM
	Valor   float64 `json:"valor"`
	Status  string  `json:"status"` // agendado, concluido ou cancelado
}

type Vacina struct {
	Pet        string `json:"pet"`
	Vacina     string `json:"vacina"`
	Vencimento string `json:"vencimento"` // data informada por você/veterinário
}

type Dados struct {
	Pets         []Pet         `json:"pets"`
	Agendamentos []Agendamento `json:"agendamentos"`
	Vacinas      []Vacina      `json:"vacinas"`
}

type Barra struct {
	Nome   string  `json:"nome"`
	Valor  float64 `json:"valor"`
	Rotulo string  `json:"rotulo"`
}

type ServicoResumo struct {
	Servico string  `json:"servico"`
	Total   int     `json:"total"`
	Receita float64 `json:"receita"`
}

type VacinaResumo struct {
	Pet        string `json:"pet"`
	Vacina     string `json:"vacina"`
	Vencimento string `json:"vencimento"`
	Situacao   string `json:"situacao"` // vencida, vence em até 30 dias, em dia
	Dias       int    `json:"dias"`     // dias até o vencimento (negativo = venceu)
}

type Frequente struct {
	Pet   string `json:"pet"`
	Total int    `json:"total"`
}

type Resumo struct {
	Referencia      string          `json:"referencia"`
	TotalPets       int             `json:"totalPets"`
	Proximos        []Agendamento   `json:"proximos"`
	PorServico      []ServicoResumo `json:"porServico"`
	ReceitaPrevista float64         `json:"receitaPrevista"`
	Vacinas         []VacinaResumo  `json:"vacinas"`
	VacinasVencidas int             `json:"vacinasVencidas"`
	VacinasVencendo int             `json:"vacinasVencendo"`
	Frequentes      []Frequente     `json:"frequentes"`
	Ressalva        string          `json:"ressalva"`
	Grafico         []Barra         `json:"grafico"`
}

func LerDados(b []byte) (Dados, error) {
	var d Dados
	if err := json.Unmarshal(b, &d); err != nil {
		return d, fmt.Errorf("JSON inválido: %w", err)
	}
	return d, nil
}

func data(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func BRL(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	partes := strings.Split(s, ".")
	inteiro := partes[0]
	neg := strings.HasPrefix(inteiro, "-")
	inteiro = strings.TrimPrefix(inteiro, "-")
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	sinal := ""
	if neg {
		sinal = "-"
	}
	return "R$ " + sinal + strings.Join(grupos, ".") + "," + partes[1]
}

// Analisar resume agenda, carteirinha (só as datas informadas) e frequência.
func Analisar(d Dados, referencia string) (Resumo, error) {
	ref, err := data(referencia)
	if err != nil {
		return Resumo{}, fmt.Errorf("referência inválida %q (use AAAA-MM-DD)", referencia)
	}
	r := Resumo{Referencia: referencia, TotalPets: len(d.Pets), Ressalva: Ressalva,
		Proximos: []Agendamento{}, PorServico: []ServicoResumo{},
		Vacinas: []VacinaResumo{}, Frequentes: []Frequente{}, Grafico: []Barra{}}
	porServico := map[string]*ServicoResumo{}
	freq := map[string]int{}
	for _, a := range d.Agendamentos {
		dt, err := data(a.Data)
		if err != nil {
			return Resumo{}, fmt.Errorf("agendamento de %s com data inválida %q", a.Pet, a.Data)
		}
		if a.Valor < 0 {
			return Resumo{}, fmt.Errorf("agendamento de %s com valor negativo", a.Pet)
		}
		if a.Status == "cancelado" {
			continue
		}
		freq[a.Pet]++
		s := porServico[a.Servico]
		if s == nil {
			s = &ServicoResumo{Servico: a.Servico}
			porServico[a.Servico] = s
		}
		s.Total++
		s.Receita += a.Valor
		if !dt.Before(ref) && a.Status != "concluido" {
			r.Proximos = append(r.Proximos, a)
			r.ReceitaPrevista += a.Valor
		}
	}
	sort.Slice(r.Proximos, func(i, j int) bool {
		if r.Proximos[i].Data != r.Proximos[j].Data {
			return r.Proximos[i].Data < r.Proximos[j].Data
		}
		return r.Proximos[i].Hora < r.Proximos[j].Hora
	})
	for _, s := range porServico {
		r.PorServico = append(r.PorServico, *s)
	}
	sort.Slice(r.PorServico, func(i, j int) bool {
		if r.PorServico[i].Receita != r.PorServico[j].Receita {
			return r.PorServico[i].Receita > r.PorServico[j].Receita
		}
		return r.PorServico[i].Servico < r.PorServico[j].Servico
	})
	for pet, total := range freq {
		r.Frequentes = append(r.Frequentes, Frequente{pet, total})
	}
	sort.Slice(r.Frequentes, func(i, j int) bool {
		if r.Frequentes[i].Total != r.Frequentes[j].Total {
			return r.Frequentes[i].Total > r.Frequentes[j].Total
		}
		return r.Frequentes[i].Pet < r.Frequentes[j].Pet
	})
	for _, v := range d.Vacinas {
		venc, err := data(v.Vencimento)
		if err != nil {
			return Resumo{}, fmt.Errorf("vacina %s de %s com vencimento inválido %q", v.Vacina, v.Pet, v.Vencimento)
		}
		dias := int(venc.Sub(ref).Hours() / 24)
		situacao := "em dia"
		switch {
		case dias < 0:
			situacao = "vencida"
			r.VacinasVencidas++
		case dias <= 30:
			situacao = "vence em até 30 dias"
			r.VacinasVencendo++
		}
		r.Vacinas = append(r.Vacinas, VacinaResumo{v.Pet, v.Vacina, v.Vencimento, situacao, dias})
	}
	sort.Slice(r.Vacinas, func(i, j int) bool { return r.Vacinas[i].Dias < r.Vacinas[j].Dias })
	for _, s := range r.PorServico {
		r.Grafico = append(r.Grafico, Barra{s.Servico, s.Receita,
			fmt.Sprintf("%d · %s", s.Total, BRL(s.Receita))})
	}
	return r, nil
}
