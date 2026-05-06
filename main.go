package main

import (
	"log"
	"net/http"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
)

func main() {
	log.Printf("Server started")

	DefaultAPIService := openapi.NewDefaultAPIService()
	DefaultAPIController := openapi.NewDefaultAPIController(DefaultAPIService)

	router := openapi.NewRouter(DefaultAPIController)

	// 📄 отдаём openapi.yaml
	router.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./api/openapi.yaml")
	})

	// 📚 Swagger UI
	router.PathPrefix("/docs/").Handler(
		http.StripPrefix("/docs/",
			http.FileServer(http.Dir("./swagger-ui")),
		),
	)

	log.Fatal(http.ListenAndServe(":8080", router))
}