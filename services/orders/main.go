// REST

package main

import (
	"encoding/json"
	"net/http"

	"pkg/common/env"
	"pkg/common/logger"
	"pkg/common/response"
)

func createOrder(w http.ResponseWriter, r *http.Request) {
	logger.Info("new order from %s", r.RemoteAddr)

	var data OrderData

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		logger.Error("cannot parse body of %s\nREASON: %s", r.RemoteAddr, err.Error())

		w.Header().Set("content-type", "text/plain-html")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid body format"))

		return
	}
	defer r.Body.Close()

	resp, err := NewOrder(&data)
	if err != nil {
		response.Error(w, err.Error())
		return
	}

	response.Ok(w, resp)
}

func getOrders(w http.ResponseWriter, r *http.Request) {
	logger.Info("listing all the orders")

	w.WriteHeader(200)
	data := map[string]any{
		"orders": ListOrders(),
	}

	resp, err := json.Marshal(data)
	if err != nil {
		logger.Error("cannot stringify data")
		return
	}
	w.Write(resp)
}

func handlers() {
	http.HandleFunc("POST /orders/new", createOrder)
	http.HandleFunc("GET /orders", getOrders)
}

func runServer() {
	port := env.Get("PORT", "4210")
	url := "http://localhost:" + port

	logger.Warn("orders db server is running at %s", url)
	http.ListenAndServe(":"+port, nil)
}

func main() {
	handlers()
	runServer()
}
