package rut

// StaticRut is a RUT with a fixed, well-known meaning.
type StaticRut string

const (
	// TestCorporateReceiver is "Empresa Ficticia Ltda", the generic corporate
	// receiver in SII XML schema examples and integration test suites.
	TestCorporateReceiver StaticRut = "77.777.777-7"
	// TestCorporateReceiverSecondary is the alternative corporate receiver in
	// SII integration test suites for credit and debit notes.
	TestCorporateReceiverSecondary StaticRut = "88.888.888-8"
	// GenericConsumer is "Consumidor Final", for sales to anonymous consumers.
	GenericConsumer StaticRut = "66.666.666-6"
	// ForeignEntity is "Receptor extranjero", for non-resident foreign buyers.
	ForeignEntity StaticRut = "55.555.555-5"
	// ForeignInvestor is "Inversion extranjera" and the "RUN de visado" of
	// foreign workers in visa processing.
	ForeignInvestor StaticRut = "44.444.444-4"
	// DigitalContentMonetization is "Plataforma Digital", for creators who bill
	// anonymous platform subscribers.
	DigitalContentMonetization StaticRut = "44.444.447-9"
	// TaxAuthority is the Servicio de Impuestos Internos (SII).
	TaxAuthority StaticRut = "60.803.000-K"
	// NationalTreasury is the Tesoreria General de la Republica.
	NationalTreasury StaticRut = "60.805.000-0"
	// FinanceUndersecretariat is the Subsecretaria de Hacienda.
	FinanceUndersecretariat StaticRut = "60.801.000-9"
	// CivilRegistry is the Servicio de Registro Civil e Identificacion.
	CivilRegistry StaticRut = "61.002.000-3"
	// BudgetOffice is the Direccion de Presupuestos (DIPRES).
	BudgetOffice StaticRut = "60.802.000-4"
	// CustomsService is the Servicio Nacional de Aduanas.
	CustomsService StaticRut = "60.804.000-5"
)

// ToRut returns the RUT of the constant.
func (s StaticRut) ToRut() Rut {
	r, _ := Parse(string(s)) // every constant above has at least two valid characters

	return r
}
