package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Gelen istekleri karşılayacağımız adres (endpoint)
	http.HandleFunc("/selam", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Merhaba! Ben Mac'te derlenip Linux'ta çalışan Go mikroservisiyim!")
	})

	fmt.Println("Sunucu 8080 portunda başlatılıyor...")
	
	// Sunucuyu 8080 portunda dış dünyaya açıyoruz
	err := http.ListenAndServe("0.0.0.0:8080", nil)
	if err != nil {
		fmt.Println("Sunucu hatası:", err)
	}
}