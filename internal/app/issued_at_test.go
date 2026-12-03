package app

import (
	"context"
	"testing"
	"time"

	"nfse/internal/adapters/simulated"
)

// TestIssuedAtBacksOffClockSkew: o dhEmi sai 30 s antes do relógio do emissor,
// para a SEFIN não ver a DPS no futuro (E0008), e nunca cai no dia anterior.
func TestIssuedAtBacksOffClockSkew(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"meio do dia recua 30 s", time.Date(2026, 12, 3, 15, 53, 32, 0, brt), time.Date(2026, 12, 3, 15, 53, 2, 0, brt)},
		{"logo após a meia-noite fica no início do dia", time.Date(2026, 12, 3, 0, 0, 10, 0, brt), time.Date(2026, 12, 3, 0, 0, 0, 0, brt)},
		{"exatamente na margem chega à meia-noite", time.Date(2026, 12, 3, 0, 0, 30, 0, brt), time.Date(2026, 12, 3, 0, 0, 0, 0, brt)},
	}
	for _, c := range cases {
		if got := issuedAt(c.now); !got.Equal(c.want) {
			t.Errorf("%s: %v, quero %v", c.name, got, c.want)
		}
	}
}

// TestEmitUsesBackedOffIssuedAt: a nota emitida grava o dhEmi recuado, não o agora cru.
func TestEmitUsesBackedOffIssuedAt(t *testing.T) {
	service, repo := newService(simulated.Emitter{})
	invoice, err := service.Emit(context.Background(), demoInput(t, repo))
	if err != nil {
		t.Fatal(err)
	}
	if want := fixedNow().Add(-clockSkewMargin); !invoice.IssuedAt.Equal(want) {
		t.Fatalf("dhEmi %v, quero %v", invoice.IssuedAt, want)
	}
}
