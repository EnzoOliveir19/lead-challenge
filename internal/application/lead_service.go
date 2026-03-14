package application

import (
	"errors"
	"lead-challenge/internal/domain"
	"lead-challenge/internal/infra"
	"strings"
)

func CreateLead(lead domain.Lead) (domain.Lead, error) {
	if strings.TrimSpace(lead.Nome) == "" {
		return domain.Lead{}, errors.New("nome é obrigatório")
	}

	if strings.TrimSpace(lead.Email) == "" {
		return domain.Lead{}, errors.New("email é obrigatório")
	}

	if !strings.Contains(lead.Email, "@") {
		return domain.Lead{}, errors.New("email inválido")
	}

	if strings.TrimSpace(lead.Telefone) == "" {
		return domain.Lead{}, errors.New("telefone é obrigatório")
	}

	if lead.VehicleID == 0 {
		return domain.Lead{}, errors.New("veículo não selecionado")
	}

	vehicle := infra.GetVehicleByID(lead.VehicleID)
	if vehicle == nil {
		return domain.Lead{}, errors.New("veículo não encontrado")
	}

	// Verifica se já existe lead com mesmo email para o mesmo veículo
	for _, l := range infra.GetAllLeads() {
		if l.Email == lead.Email && l.VehicleID == lead.VehicleID {
			return domain.Lead{}, errors.New("já existe um lead ativo para este veículo com este email")
		}
	}

	return infra.SaveLead(lead), nil
}
