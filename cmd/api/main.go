package main

import (
	"log"
	"net/http"
	"simplehttp/internal/handler"
	"simplehttp/internal/service"
)

func main() {
	greetingService := service.NewGreetingService()
	helloHandler := handler.NewHelloHandler(greetingService)

	mux := http.NewServeMux()
	mux.Handle("/hello-world", helloHandler)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("could not listen on port 8080 %v", err)
	}
}
