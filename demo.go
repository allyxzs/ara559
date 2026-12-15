package main

import (
	"fmt"
	"strings"
)

// DadosDemo: pet shop fictício, referência fixa — demo determinística offline.
func DadosDemo() Dados {
	return Dados{
		Pets: []Pet{
			{"Bidu", "cachorro", "Marina"}, {"Mel", "gata", "Carlos"},
			{"Thor", "cachorro", "Paula"}, {"Nina", "gata", "Marina"},
			{"Fred", "cachorro", "João"},
		},
		Agendamentos: []Agendamento{
			{"Bidu", "banho", "2026-12-16", "09:00", 60, "agendado"},
			{"Mel", "consulta", "2026-12-16", "10:30", 180, "agendado"},
			{"Thor", "tosa", "2026-12-17", "14:00", 90, "agendado"},
			{"Nina", "banho", "2026-12-18", "11:00", 55, "agendado"},
			{"Bidu", "tosa", "2026-12-20", "09:30", 85, "agendado"},
			{"Fred", "banho", "2026-12-12", "08:00", 60, "concluido"},
			{"Bidu", "banho", "2026-12-05", "09:00", 60, "concluido"},
			{"Mel", "banho", "2026-12-19", "15:00", 55, "cancelado"},
		},
		Vacinas: []Vacina{
			{"Bidu", "V10", "2027-03-10"}, {"Mel", "V4", "2026-12-28"},
			{"Thor", "antirrábica", "2026-11-30"}, {"Nina", "V4", "2027-06-01"},
			{"Fred", "V10", "2027-01-05"},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(DadosDemo(), DataDemo)
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 559 — Pet Shops & Veterinárias · demo (referência %s, dados fictícios)\n", r.Referencia)
	fmt.Fprintf(&b, "pets na carteirinha: %d · receita prevista da agenda: %s\n", r.TotalPets, BRL(r.ReceitaPrevista))
	b.WriteString("próximos agendamentos:\n")
	for _, a := range r.Proximos {
		fmt.Fprintf(&b, "  %s %s · %s — %s (%s)\n", a.Data, a.Hora, a.Pet, a.Servico, BRL(a.Valor))
	}
	b.WriteString("carteirinha de vacinação (datas informadas):\n")
	for _, v := range r.Vacinas {
		fmt.Fprintf(&b, "  %s · %s vence %s — %s\n", v.Pet, v.Vacina, v.Vencimento, v.Situacao)
	}
	fmt.Fprintf(&b, "vencidas: %d · vencendo em até 30 dias: %d\n", r.VacinasVencidas, r.VacinasVencendo)
	if len(r.Frequentes) > 0 {
		fmt.Fprintf(&b, "pet mais frequente: %s (%d visitas)\n", r.Frequentes[0].Pet, r.Frequentes[0].Total)
	}
	fmt.Fprintf(&b, "ressalva: %s\n", Ressalva)
	return b.String()
}
