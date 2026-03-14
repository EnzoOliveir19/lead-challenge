package infra

import "lead-challenge/internal/domain"

var vehicles = []domain.Vehicle{
	{ID: 1, Marca: "Honda", Modelo: "Civic", Ano: 2023, Cor: "Preto", Quilometragem: 15000, Preco: 120000, Imagem: "https://images.unsplash.com/photo-1606664515524-ed2f786a0bd6?w=800"},
	{ID: 2, Marca: "Toyota", Modelo: "Corolla", Ano: 2022, Cor: "Branco", Quilometragem: 30000, Preco: 115000, Imagem: "https://images.unsplash.com/photo-1621007947382-bb3c3994e3fb?w=800"},
	{ID: 3, Marca: "Volkswagen", Modelo: "Golf", Ano: 2023, Cor: "Prata", Quilometragem: 8000, Preco: 135000, Imagem: "https://images.unsplash.com/photo-1541899481282-d53bffe3c35d?w=800"},
}

func GetAllVehicles() []domain.Vehicle {
	return vehicles
}

func GetVehicleByID(id int) *domain.Vehicle {
	for _, v := range vehicles {
		if v.ID == id {
			return &v
		}
	}
	return nil
}
