package main

import (
	"ascii/asciiart"
	"fmt"
	"html/template"
	"net/http"
)

var tmpl, _ = template.ParseFiles("template/index.html")

type PageData struct {
	Result string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/asciiart", http.StatusSeeOther)
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		err := tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	if r.Method == http.MethodPost {
		input := r.FormValue("input")
		fmt.Println(input)
		bannerName := r.FormValue("banner")
		fmt.Println(bannerName)

		banner, err := asciiart.LoadBanner("banners/" + bannerName)
		fmt.Println(asciiart.LoadBanner("banners/" + bannerName))

		if err != nil {
			http.Error(w, "bad requestl", http.StatusBadRequest)
			return
		}
		fmt.Println(asciiart.LoadBanner("banners/" + bannerName))

		_, err = asciiart.ValidateInput(input)
		if err != nil {
			http.Error(w, "bad requestv", http.StatusBadRequest)
		}

		result := asciiart.GenerateArt(input, banner)

		err = tmpl.Execute(w, PageData{
			Result: result,
		})
		if err != nil {
			http.Error(w, "Bad Requeste", http.StatusBadRequest)
		}

	}
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/asciiart", asciiHandler)
	fmt.Println("Listening at port:8080")
	http.ListenAndServe(":8080", nil)

}
