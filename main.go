package main

import (
	"net/http"
	"log"
)

func handleHealthz(writer http.ResponseWriter, req *http.Request){
	
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(".")))
	mux.HandleFunc("/healthz", func)
	var serve http.Server = http.Server{
		Addr: ":8080",
		Handler: mux,
	}
	if err := serve.ListenAndServe(); err != nil {
    	log.Fatal(err)
	}
}