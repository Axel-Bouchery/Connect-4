package main

import (
	"log"
	"net/http"
	"power-four/funcs"
)

func main() {
	http.HandleFunc("/", funcs.HomeHandler)
	http.HandleFunc("/game", funcs.GameHandler)
	http.HandleFunc("/play", funcs.PlayHandler)
	http.HandleFunc("/board", funcs.BoardHandler)
	http.HandleFunc("/reset", funcs.ResetHandler)

	fs := http.FileServer(http.Dir("./styles/"))
	http.Handle("/styles/", http.StripPrefix("/styles/", fs))
	fs = http.FileServer(http.Dir("./static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	fs = http.FileServer(http.Dir("./icons/"))
	http.Handle("/icons/", http.StripPrefix("/icons/", fs))
	// Serve the root-level script.js
	http.Handle("/script.js", http.FileServer(http.Dir(".")))
	

	log.Println("http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
