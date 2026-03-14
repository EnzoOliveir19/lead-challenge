package adapters

import "net/http"

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", GetVehicles)
	mux.HandleFunc("/form", GetForm)
	mux.HandleFunc("/leads", CreateLead)
	mux.HandleFunc("/success", GetSuccess)
}
