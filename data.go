package main

import "time"

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

type Customer struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	City    string `json:"city"`
	Segment string `json:"segment"`
}

type Sale struct {
	ID         int       `json:"id"`
	ProductID  int       `json:"product_id"`
	CustomerID int       `json:"customer_id"`
	Quantity   int       `json:"quantity"`
	Total      float64   `json:"total"`
	Date       time.Time `json:"date"`
	Status     string    `json:"status"`
}

type SaleDetail struct {
	ID       int       `json:"id"`
	Product  string    `json:"product"`
	Customer string    `json:"customer"`
	Quantity int       `json:"quantity"`
	Total    float64   `json:"total"`
	Date     time.Time `json:"date"`
	Status   string    `json:"status"`
}

type Stats struct {
	TotalSales   int     `json:"total_sales"`
	TotalRevenue float64 `json:"total_revenue"`
	AvgSaleValue float64 `json:"avg_sale_value"`
	TopProduct   string  `json:"top_product"`
	TopCustomer  string  `json:"top_customer"`
}

var products = []Product{
	{1, "MacBook Pro 14", "Laptop", 1999.99, 25},
	{2, "iPhone 16 Pro", "Phone", 1099.99, 50},
	{3, "iPad Air", "Tablet", 599.99, 30},
	{4, "AirPods Max", "Headphones", 549.99, 15},
	{5, "Dell UltraSharp 27", "Monitor", 749.99, 10},
	{6, "Logitech MX Keys", "Keyboard", 199.99, 40},
	{7, "Logitech MX Master 3S", "Mouse", 99.99, 60},
	{8, "Sony WH-1000XM5", "Headphones", 399.99, 20},
	{9, "LG UltraWide 34", "Monitor", 899.99, 8},
	{10, "Samsung Galaxy Tab S9", "Tablet", 799.99, 12},
}

var customers = []Customer{
	{1, "Alice Johnson", "alice@example.com", "San Francisco", "Enterprise"},
	{2, "Bob Smith", "bob@example.com", "New York", "SMB"},
	{3, "Charlie Lee", "charlie@example.com", "Austin", "Startup"},
	{4, "Diana Ross", "diana@example.com", "Chicago", "Enterprise"},
	{5, "Eve Davis", "eve@example.com", "Seattle", "SMB"},
	{6, "Frank Miller", "frank@example.com", "Boston", "Enterprise"},
	{7, "Grace Wang", "grace@example.com", "San Jose", "Startup"},
	{8, "Henry Brown", "henry@example.com", "Denver", "SMB"},
	{9, "Ivy Chen", "ivy@example.com", "Portland", "Startup"},
	{10, "Jack Wilson", "jack@example.com", "Miami", "Enterprise"},
}

var sales = []Sale{
	{1, 1, 1, 2, 3999.98, parseDate("2025-01-15"), "completed"},
	{2, 2, 2, 1, 1099.99, parseDate("2025-01-18"), "completed"},
	{3, 4, 3, 3, 1649.97, parseDate("2025-01-22"), "completed"},
	{4, 6, 4, 5, 999.95, parseDate("2025-02-01"), "completed"},
	{5, 7, 5, 10, 999.90, parseDate("2025-02-05"), "completed"},
	{6, 3, 6, 2, 1199.98, parseDate("2025-02-10"), "completed"},
	{7, 8, 7, 4, 1599.96, parseDate("2025-02-14"), "completed"},
	{8, 5, 8, 1, 749.99, parseDate("2025-02-20"), "completed"},
	{9, 9, 9, 1, 899.99, parseDate("2025-03-01"), "completed"},
	{10, 10, 10, 3, 2399.97, parseDate("2025-03-05"), "completed"},
	{11, 1, 2, 1, 1999.99, parseDate("2025-03-10"), "completed"},
	{12, 2, 3, 2, 2199.98, parseDate("2025-03-12"), "completed"},
	{13, 3, 4, 1, 599.99, parseDate("2025-03-18"), "completed"},
	{14, 4, 5, 2, 1099.98, parseDate("2025-03-22"), "completed"},
	{15, 6, 6, 3, 599.97, parseDate("2025-04-01"), "completed"},
	{16, 7, 7, 8, 799.92, parseDate("2025-04-05"), "completed"},
	{17, 8, 8, 2, 799.98, parseDate("2025-04-10"), "completed"},
	{18, 5, 9, 1, 749.99, parseDate("2025-04-15"), "completed"},
	{19, 9, 10, 2, 1799.98, parseDate("2025-04-20"), "completed"},
	{20, 10, 1, 1, 799.99, parseDate("2025-04-25"), "completed"},
	{21, 1, 3, 1, 1999.99, parseDate("2025-05-01"), "pending"},
	{22, 2, 4, 3, 3299.97, parseDate("2025-05-05"), "pending"},
	{23, 7, 5, 5, 499.95, parseDate("2025-05-08"), "processing"},
	{24, 3, 6, 2, 1199.98, parseDate("2025-05-12"), "processing"},
	{25, 4, 7, 1, 549.99, parseDate("2025-05-15"), "completed"},
}

func parseDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func getSaleDetail(s Sale) SaleDetail {
	p := findProduct(s.ProductID)
	c := findCustomer(s.CustomerID)
	pName := "Unknown"
	cName := "Unknown"
	if p != nil {
		pName = p.Name
	}
	if c != nil {
		cName = c.Name
	}
	return SaleDetail{
		ID:       s.ID,
		Product:  pName,
		Customer: cName,
		Quantity: s.Quantity,
		Total:    s.Total,
		Date:     s.Date,
		Status:   s.Status,
	}
}

func findProduct(id int) *Product {
	for _, p := range products {
		if p.ID == id {
			return &p
		}
	}
	return nil
}

func findCustomer(id int) *Customer {
	for _, c := range customers {
		if c.ID == id {
			return &c
		}
	}
	return nil
}
