package bonds

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/makarychev13/bonds-calc/internal/domain/bond"
)

type searchReq struct {
	Query string
}

type searchRes struct {
	Bonds []bond.Info
}

type SearchHandler struct {
	finder bondsFinder
}

type bondsFinder interface {
	FindBonds(ctx context.Context, query string) ([]bond.Info, error)
}

func NewSearchHandler(finder bondsFinder) *SearchHandler {
	return &SearchHandler{finder: finder}
}

func (h *SearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req searchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b, err := h.finder.FindBonds(r.Context(), req.Query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(searchRes{
		Bonds: b,
	})
}
