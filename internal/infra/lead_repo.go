package infra

import "lead-challenge/internal/domain"

var leads = []domain.Lead{}

func SaveLead(lead domain.Lead) domain.Lead {
	lead.ID = len(leads) + 1
	leads = append(leads, lead)
	return lead
}

func GetAllLeads() []domain.Lead {
	return leads
}
