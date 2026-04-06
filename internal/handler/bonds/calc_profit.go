package bonds

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/makarychev13/bonds-calc/internal/domain/bond"
	"github.com/makarychev13/bonds-calc/internal/domain/money"
	"github.com/makarychev13/bonds-calc/internal/usecase/bonds"
)

type ProfitHandler struct {
	calculator profitCalculator
}

type profitCalculator interface {
	CalcProfit(ctx context.Context, p bonds.Portfolio) (bonds.Profit, error)
}

type profitRequest struct {
	Bonds []portfolioItem
}

type portfolioItem struct {
	Info  bond.Info
	Count uint
}

type profitResponse struct {
	Payments []payment
	Absolute money.Money
	Relative float32
}

type payment struct {
	Date   time.Time
	Profit money.Money
}

func NewProfitHandler(calculator profitCalculator) *ProfitHandler {
	return &ProfitHandler{calculator: calculator}
}

func (h *ProfitHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req profitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p, err := h.calculator.CalcProfit(r.Context(), toPortfolio(req))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(toProfitResponse(p))
}
