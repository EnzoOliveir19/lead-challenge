package adapters

import (
	"fmt"
	"html/template"
	"lead-challenge/internal/application"
	"lead-challenge/internal/domain"
	"lead-challenge/internal/infra"
	"net/http"
	"strconv"
)

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"formatPreco": func(v float64) string {
		intPart := int(v)
		decPart := fmt.Sprintf("%02d", int((v-float64(intPart))*100))

		s := fmt.Sprintf("%d", intPart)
		result := ""
		for i, c := range s {
			if i > 0 && (len(s)-i)%3 == 0 {
				result += "."
			}
			result += string(c)
		}
		return result + "," + decPart
	},
}).ParseGlob("templates/*.html"))

func GetVehicles(w http.ResponseWriter, r *http.Request) {
	vehicles := infra.GetAllVehicles()
	tmpl.ExecuteTemplate(w, "index.html", vehicles)
}

func GetForm(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	vehicle := infra.GetVehicleByID(id)
	if vehicle == nil {
		http.Error(w, "Veículo não encontrado", http.StatusNotFound)
		return
	}

	tmpl.ExecuteTemplate(w, "form.html", map[string]interface{}{
		"Vehicle": vehicle,
		"Error":   "",
	})
}

func CreateLead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	vehicleID, _ := strconv.Atoi(r.FormValue("vehicle_id"))

	lead := domain.Lead{
		Nome:      r.FormValue("nome"),
		Email:     r.FormValue("email"),
		Telefone:  r.FormValue("telefone"),
		VehicleID: vehicleID,
	}

	_, err := application.CreateLead(lead)
	if err != nil {
		vehicle := infra.GetVehicleByID(vehicleID)
		tmpl.ExecuteTemplate(w, "form.html", map[string]interface{}{
			"Vehicle": vehicle,
			"Error":   err.Error(),
		})
		return
	}

	http.Redirect(w, r, "/success", http.StatusSeeOther)
}

func GetSuccess(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "success.html", nil)
}
