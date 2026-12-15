package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"Bidu", "vencidas: 1", "vence em até 30 dias", "Não orienta cuidado veterinário"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
}

func TestAnalisarDemo(t *testing.T) {
	r, err := Analisar(DadosDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalPets != 5 || len(r.Proximos) != 5 {
		t.Fatalf("pets=%d próximos=%d", r.TotalPets, len(r.Proximos))
	}
	// 60+180+90+55+85 = 470 (cancelado e concluídos fora da agenda futura)
	if r.ReceitaPrevista != 470 {
		t.Fatalf("receita prevista = %v", r.ReceitaPrevista)
	}
	if r.VacinasVencidas != 1 || r.VacinasVencendo != 2 {
		t.Fatalf("vencidas=%d vencendo=%d", r.VacinasVencidas, r.VacinasVencendo)
	}
	if r.Frequentes[0].Pet != "Bidu" || r.Frequentes[0].Total != 3 {
		t.Fatalf("frequente = %+v", r.Frequentes[0])
	}
	if r.Proximos[0].Pet != "Bidu" || r.Proximos[0].Hora != "09:00" {
		t.Fatalf("primeiro próximo = %+v", r.Proximos[0])
	}
}

func TestErros(t *testing.T) {
	if _, err := Analisar(DadosDemo(), "15/12/2026"); err == nil {
		t.Fatal("referência inválida deveria falhar")
	}
	d := DadosDemo()
	d.Vacinas[0].Vencimento = "amanhã"
	if _, err := Analisar(d, DataDemo); err == nil {
		t.Fatal("vencimento inválido deveria falhar")
	}
	if _, err := LerDados([]byte("{oops")); err == nil {
		t.Fatal("JSON inválido deveria falhar")
	}
}

func TestBRL(t *testing.T) {
	if BRL(1234.5) != "R$ 1.234,50" || BRL(60) != "R$ 60,00" {
		t.Fatalf("BRL errado: %s %s", BRL(1234.5), BRL(60))
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "consulta") {
		t.Fatal("gráfico não determinístico ou sem serviços")
	}
}
