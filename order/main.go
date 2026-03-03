package main

import (
	"encoding/json"
	"net/http"
	"io/ioutil"
	"fmt"
	"strconv"
)

type Item struct {
	Name string `json:"name"`
	Price int `json:"price"`
}

type Order struct {
	ID     int    `json:"id"`
	CustomerID int    `json:"customer_id"`
	ItemID int    `json:"item_id"`
	Status string `json:"status"`
	Item   *Item  `json:"item,omitempty"` // embedded item details
}

var orders = []Order{
	{
		ID:         1,
		CustomerID: 1,
		ItemID:     0,
		Status:     "CREATED",
		Item:       &Item{Name: "bag", Price: 10000},
	},
	{
		ID:         2,
		CustomerID: 2,
		ItemID:     1,
		Status:     "CREATED",
		Item:       &Item{Name: "shoe", Price: 20000},
	},
	{
		ID:         3,
		CustomerID: 1,
		ItemID:     2,
		Status:     "CREATED",
		Item:       &Item{Name: "watch", Price: 30000},
	},
}

//fetch items from items service
func fetchItems(ItemID int)(*Item, error) {
	resp,err := http.Get(fmt.Sprintf("http://localhost:3001/items/%d", ItemID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("item not found")
	}

	body, _ := ioutil.ReadAll(resp.Body)
	var item Item
	err = json.Unmarshal(body, &item)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// GET /orders
func getOrders(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(orders)
}

// GET /orders/:id
func getOrderById(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/orders/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid order ID"))
		return
	}

	for _, order := range orders {
		if order.ID == id {
			json.NewEncoder(w).Encode(order)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("Order not found"))
}

var customerID = 1

// POST /orders
func createOrder(w http.ResponseWriter, r *http.Request) {
	var order Order
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request"))
		return
	}

	// Fetch item details from Item Service
	item, err := fetchItems(order.ItemID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Item not found"))
		return
	}

	order.ID = len(orders) + 1
	order.CustomerID = customerID
	order.Status = "CREATED"
	order.Item = item

	orders = append(orders, order)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}


func main(){

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getOrders(w, r)
		} else if r.Method == "POST" {
			createOrder(w, r)
		}
	})

	 http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == "GET" {
            getOrderById(w, r)
        }
    })

	fmt.Println("Order service running on port 3002")
	http.ListenAndServe(":3002", nil)
	
}