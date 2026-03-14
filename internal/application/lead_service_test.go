package application

import (
	"lead-challenge/internal/domain"
	"testing"
)

func TestCreateLead_Sucesso(t *testing.T) {
	lead := domain.Lead{
		Nome:      "Enzo Gabriel",
		Email:     "enzo@email.com",
		Telefone:  "11999999999",
		VehicleID: 1,
	}

	result, err := CreateLead(lead)

	if err != nil {
		t.Errorf("esperava sucesso mas recebeu erro: %v", err)
	}

	if result.Nome != lead.Nome {
		t.Errorf("esperava nome %s mas recebeu %s", lead.Nome, result.Nome)
	}
}

func TestCreateLead_SemNome(t *testing.T) {
	lead := domain.Lead{
		Nome:      "",
		Email:     "enzo@email.com",
		Telefone:  "11999999999",
		VehicleID: 1,
	}

	_, err := CreateLead(lead)

	if err == nil {
		t.Error("esperava erro de nome obrigatório mas não recebeu nenhum")
	}
}

func TestCreateLead_EmailInvalido(t *testing.T) {
	lead := domain.Lead{
		Nome:      "Enzo Gabriel",
		Email:     "emailsemarroba",
		Telefone:  "11999999999",
		VehicleID: 1,
	}

	_, err := CreateLead(lead)

	if err == nil {
		t.Error("esperava erro de email inválido mas não recebeu nenhum")
	}
}
