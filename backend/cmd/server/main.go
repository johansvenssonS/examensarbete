package main

import (
	"fmt"
	"net/http"
)

const port = ":8080"


//Startpunkt för program anropas och när return avslutas program.
func main(){
	//Deklarerar var härledd ifrån höger -> 
	//Skapar en router, url mönster till funktioner.
	mux :=  http.NewServeMux()

	//Registrerar en rad i router-tabellen, när GET anrop till /api/health "anropa" health
	mux.HandleFunc("GET /api/health", health )


	//Här öppnar vi port 8080 för att ta emot förfrågningar, anropar mux routern ^
	err := http.ListenAndServe(port, mux)
	// När ListenAndServe avslutas/returnerar tar err emot det, alltså err != null/nil(go?)
	// Kan med fördel byta if-satsen till log.Fatal(http.ListenAndServe(":8080", mux)) för felkod 1 när program avslutas
	if err != nil {
		//Här kan man sköta ErrorHantering
		fmt.Println("Något gick fel:", err)
		// log.Fatal(err)
	}
}

//"Controller" routern anropar den med två arg när någon gör anrop.
// w: är kanalen tbx till klienten "svaret"
// r : en referens till Requesten som inkomm  
func health( w http.ResponseWriter, r *http.Request) {
	//Går att sätta typ på response, behöver en type .. struct då 
	//w.Header().Set("Content-Type", "application/json")

	//header
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	//Status, Ok 200
	w.WriteHeader(http.StatusOK)



	//w.Write tar endast emot typen []byte, sträng konverteras här
	w.Write([]byte("Servern är igång och lyssnar"))
	// w.Write returnerar även potentiell error, kan skriva _ , err := w.Write([]byte("Servern..."))
	// kallas blank identifier
}





