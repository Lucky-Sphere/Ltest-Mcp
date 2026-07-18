package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *MCPError `json:"error,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MCPTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]PropertySchema `json:"properties"`
}

type PropertySchema struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

type SSESession struct {
	ID    string
	ch    chan string
	done  chan struct{}
	close sync.Once
}

var (
	sessions   = map[string]*SSESession{}
	sessionsMu sync.Mutex
	sessionID  int
)

func newSessionID() string {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	sessionID++
	return fmt.Sprintf("sess_%d", sessionID)
}

func registerSession(s *SSESession) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	sessions[s.ID] = s
}

func unregisterSession(id string) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	delete(sessions, id)
}

func getSession(id string) *SSESession {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	return sessions[id]
}

func mcpHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if !checkMCPAuth(r) {
			writeJSON(w, http.StatusOK, MCPResponse{
				JSONRPC: "2.0",
				ID:      nil,
				Error:   &MCPError{Code: -32001, Message: "unauthorized: provide api_key query param or X-API-Key header"},
			})
			return
		}
		mcpSSEHandler(w, r)
		return
	}
	if r.Method == http.MethodPost {
		mcpPostHandler(w, r)
		return
	}
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func mcpSSEHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	sess := &SSESession{
		ID:   newSessionID(),
		ch:   make(chan string, 64),
		done: make(chan struct{}),
	}
	registerSession(sess)
	defer unregisterSession(sess.ID)

	endpoint := fmt.Sprintf("/mcp/message?id=%s", sess.ID)
	if ak := r.URL.Query().Get("api_key"); ak != "" {
		endpoint += "&api_key=" + ak
	}
	fmt.Fprintf(w, "event: endpoint\ndata: %s\n\n", endpoint)
	flusher.Flush()

	notify := r.Context().Done()
	for {
		select {
		case <-notify:
			return
		case msg := <-sess.ch:
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
			flusher.Flush()
		case <-sess.done:
			return
		}
	}
}

func mcpPostHandler(w http.ResponseWriter, r *http.Request) {
	if !checkMCPAuth(r) {
		writeJSON(w, http.StatusOK, MCPResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error:   &MCPError{Code: -32001, Message: "unauthorized: provide api_key query param or X-API-Key header"},
		})
		return
	}
	var req MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, MCPResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error:   &MCPError{Code: -32700, Message: "Parse error"},
		})
		return
	}

	if req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusBadRequest, MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &MCPError{Code: -32600, Message: "Invalid Request"},
		})
		return
	}

	resp := handleMCPMethod(req)
	if resp.JSONRPC != "" {
		writeJSON(w, http.StatusOK, resp)
	} else {
		w.WriteHeader(http.StatusAccepted)
	}

	sessID := r.URL.Query().Get("id")
	if sessID != "" {
		if sess := getSession(sessID); sess != nil {
			data, _ := json.Marshal(resp)
			select {
			case sess.ch <- string(data):
			default:
			}
		}
	}
}

func handleMCPMethod(req MCPRequest) MCPResponse {
	switch req.Method {
	case "initialize":
		return MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]string{
					"name":    "luckysphere",
					"version": "1.0.0",
				},
			},
		}

	case "notifications/initialized":
		return MCPResponse{} // no response for notifications

	case "ping":
		return MCPResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}

	case "tools/list":
		tools := []MCPTool{
			{
				Name:        "get_sales",
				Description: "List all sales with product and customer details",
				InputSchema: InputSchema{Type: "object", Properties: map[string]PropertySchema{}},
			},
			{
				Name:        "get_sale",
				Description: "Get a single sale by ID",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]PropertySchema{
						"id": {Type: "integer", Description: "Sale ID"},
					},
				},
			},
			{
				Name:        "get_products",
				Description: "List all products",
				InputSchema: InputSchema{Type: "object", Properties: map[string]PropertySchema{}},
			},
			{
				Name:        "get_customers",
				Description: "List all customers",
				InputSchema: InputSchema{Type: "object", Properties: map[string]PropertySchema{}},
			},
			{
				Name:        "get_stats",
				Description: "Get sales statistics and KPIs",
				InputSchema: InputSchema{Type: "object", Properties: map[string]PropertySchema{}},
			},
			{
				Name:        "create_sale",
				Description: "Create a new sale record",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]PropertySchema{
						"product_id":  {Type: "integer", Description: "Product ID"},
						"customer_id": {Type: "integer", Description: "Customer ID"},
						"quantity":    {Type: "integer", Description: "Quantity"},
						"total":       {Type: "number", Description: "Total amount"},
						"status":      {Type: "string", Description: "Sale status", Enum: []string{"pending", "processing", "completed", "cancelled"}},
					},
				},
			},
		}
		return MCPResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": tools}}

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return MCPResponse{JSONRPC: "2.0", ID: req.ID, Error: &MCPError{Code: -32602, Message: "Invalid params"}}
		}

		var result any
		switch params.Name {
		case "get_sales":
			details := make([]SaleDetail, len(sales))
			for i, s := range sales {
				details[i] = getSaleDetail(s)
			}
			result = mcpTextResult(details)

		case "get_sale":
			var args struct{ ID int `json:"id"` }
			json.Unmarshal(params.Arguments, &args)
			found := false
			for _, s := range sales {
				if s.ID == args.ID {
					result = mcpTextResult(getSaleDetail(s))
					found = true
					break
				}
			}
			if !found {
				result = mcpTextResult(map[string]string{"error": fmt.Sprintf("sale %d not found", args.ID)})
			}

		case "get_products":
			result = mcpTextResult(products)

		case "get_customers":
			result = mcpTextResult(customers)

		case "get_stats":
			result = mcpTextResult(computeStats())

		case "create_sale":
			s := Sale{ID: len(sales) + 1, Date: time.Now()}
			json.Unmarshal(params.Arguments, &s)
			sales = append(sales, s)
			result = mcpTextResult(getSaleDetail(s))

		default:
			return MCPResponse{JSONRPC: "2.0", ID: req.ID, Error: &MCPError{Code: -32601, Message: fmt.Sprintf("Tool '%s' not found", params.Name)}}
		}
		return MCPResponse{JSONRPC: "2.0", ID: req.ID, Result: result}

	default:
		return MCPResponse{JSONRPC: "2.0", ID: req.ID, Error: &MCPError{Code: -32601, Message: fmt.Sprintf("Method '%s' not found", req.Method)}}
	}
}

func mcpTextResult(data any) map[string]any {
	b, _ := json.Marshal(data)
	return map[string]any{
		"content": []map[string]any{
			{"type": "text", "text": string(b)},
		},
	}
}

func computeStats() Stats {
	var totalRevenue float64
	productSales := make(map[int]int)
	customerSales := make(map[int]float64)
	for _, s := range sales {
		totalRevenue += s.Total
		productSales[s.ProductID] += s.Quantity
		customerSales[s.CustomerID] += s.Total
	}
	topProductID, maxQty := 0, 0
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
	return Stats{
		TotalSales:   len(sales),
		TotalRevenue: totalRevenue,
		AvgSaleValue: totalRevenue / float64(len(sales)),
		TopProduct:   topProduct,
		TopCustomer:  topCustomer,
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/sales", handleSales)
	mux.HandleFunc("/api/sales/", handleSales)
	mux.HandleFunc("/api/products", handleProducts)
	mux.HandleFunc("/api/customers", handleCustomers)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/mcp", mcpHandler)
	mux.HandleFunc("/mcp/message", mcpPostHandler)
	mux.HandleFunc("/mcp/message/", mcpPostHandler)

	handler := corsMiddleware(mux)
	handler = apiKeyMiddleware(handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Lucky Sphere API running on http://localhost%s", addr)
	log.Printf("  REST: http://localhost%s/api/sales", addr)
	log.Printf("  MCP SSE: http://localhost%s/mcp", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func apiKeyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/mcp") {
			next.ServeHTTP(w, r)
			return
		}
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.URL.Query().Get("api_key")
		}
		expected := os.Getenv("API_KEY")
		if expected == "" {
			http.Error(w, `{"error":"server not configured with API_KEY"}`, http.StatusInternalServerError)
			return
		}
		if key != expected {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or missing API key"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func checkMCPAuth(r *http.Request) bool {
	key := r.Header.Get("X-API-Key")
	if key == "" {
		key = r.URL.Query().Get("api_key")
	}
	expected := os.Getenv("API_KEY")
	return expected != "" && key == expected
}
