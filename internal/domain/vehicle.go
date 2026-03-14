package domain

type Vehicle struct {
	ID            int     `json:"id"`
	Marca         string  `json:"marca"`
	Modelo        string  `json:"modelo"`
	Ano           int     `json:"ano"`
	Cor           string  `json:"cor"`
	Quilometragem int     `json:"quilometragem"`
	Preco         float64 `json:"preco"`
	Imagem        string  `json:"imagem"`
}
