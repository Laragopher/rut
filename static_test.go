package rut_test

import (
	"testing"

	"github.com/laragopher/rut"
)

func TestStaticRut(t *testing.T) {
	tests := map[rut.StaticRut]string{
		rut.TestCorporateReceiver:          "77.777.777-7",
		rut.TestCorporateReceiverSecondary: "88.888.888-8",
		rut.GenericConsumer:                "66.666.666-6",
		rut.ForeignEntity:                  "55.555.555-5",
		rut.ForeignInvestor:                "44.444.444-4",
		rut.DigitalContentMonetization:     "44.444.447-9",
		rut.TaxAuthority:                   "60.803.000-K",
		rut.NationalTreasury:               "60.805.000-0",
		rut.FinanceUndersecretariat:        "60.801.000-9",
		rut.CivilRegistry:                  "61.002.000-3",
		rut.BudgetOffice:                   "60.802.000-4",
		rut.CustomsService:                 "60.804.000-5",
	}
	for static, want := range tests {
		if string(static) != want {
			t.Errorf("%s: got %s", want, static)
		}
		if got := static.ToRut(); got != mustParse(t, want) || got.Format(rut.FormatStrict) != want {
			t.Errorf("%s: ToRut %+v", want, got)
		}
	}
}
