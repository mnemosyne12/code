package main

import (
	"fmt"
	"net/http"

	"github.com/mnemosyne12/code/go/udemy/bwa/hello-world/pkg/handlers"
)

const portNumber = ":8080"

func main() {

	http.HandleFunc("/", handlers.Home)
	http.HandleFunc("/about", handlers.About)
	fmt.Printf("Starting application on port %s\n", portNumber)

	_ = http.ListenAndServe(portNumber, nil)

}
