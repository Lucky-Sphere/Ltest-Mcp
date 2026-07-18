package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleSales(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/sales")
	path = strings.TrimPrefix(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			details := make([]SaleDetail, len(sales))
			for i, s := range sales {
				details[i] = getSaleDetail(s)
			}
			writeJSON(w, http.StatusOK, details)
			return
		case http.MethodPost:
			var s Sale
			if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
				writeError(w, http.StatusBadRequest, "invalid request body")
				return
			}
			s.ID = len(sales) + 1
			if s.Date.IsZero() {
				s.Date = parseDate("2025-06-01")
			}
			if s.Status == "" {
				s.Status = "pending"
			}
			sales = append(sales, s)
			writeJSON(w, http.StatusCreated, getSaleDetail(s))
			return
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	id, err := strconv.Atoi(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid sale id")
		return
	}

	for _, s := range sales {
		if s.ID == id {
			writeJSON(w, http.StatusOK, getSaleDetail(s))
			return
		}
	}
	writeError(w, http.StatusNotFound, "sale not found")
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, products)
}

func handleCustomers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, customers)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if len(sales) == 0 {
		writeJSON(w, http.StatusOK, Stats{})
		return
	}

	var totalRevenue float64
	productSales := make(map[int]int)
	customerSales := make(map[int]float64)

	for _, s := range sales {
		totalRevenue += s.Total
		productSales[s.ProductID] += s.Quantity
		customerSales[s.CustomerID] += s.Total
	}

	topProductID := 0
	maxQty := 0
	for pid, qty := range productSales {
		if qty > maxQty {
			maxQty = qty
			topProductID = pid
		}
	}

	topCustomerID := 0
	maxSpend := 0.0
	for cid, spend := range customerSales {
		if spend > maxSpend {
			maxSpend = spend
			topCustomerID = cid
		}
	}

	topProduct := "Unknown"
	if p := findProduct(topProductID); p != nil {
		topProduct = p.Name
	}
	topCustomer := "Unknown"
	if c := findCustomer(topCustomerID); c != nil {
		topCustomer = c.Name
	}

	stats := Stats{
		TotalSales:   len(sales),
		TotalRevenue: totalRevenue,
		AvgSaleValue: totalRevenue / float64(len(sales)),
		TopProduct:   topProduct,
		TopCustomer:  topCustomer,
	}
	writeJSON(w, http.StatusOK, stats)
}
