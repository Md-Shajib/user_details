package server

import (
	"log"
	"net/http"
	iface "user-details/interfaces"
)

func Start(address string, userHandler *iface.UserHandler) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", userHandler.GetUser)

	log.Println("Server start at: ", address)
	
	return (http.ListenAndServe(address, mux))
}
