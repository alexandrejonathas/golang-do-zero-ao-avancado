package endpoints

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi"
)

func (h *Handler) FindById(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	id := chi.URLParam(r, "id")
	fmt.Println("ID:", id)
	return map[string]string{"id": id}, 200, nil
}