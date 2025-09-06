package main

import (
		"log"
		"net/http"	
		"file-organizer/api"
	)


func main() {


	http.HandleFunc("/organize", api.OrganizeHandler)

	log.Println("🚀 File Organizer API running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
	
}

