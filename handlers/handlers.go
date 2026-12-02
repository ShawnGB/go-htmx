package handlers

import (
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplates(w, "hero", nil)
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	RenderTemplates(w, "about", nil)
}
