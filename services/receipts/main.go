// REST

package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"

	"pkg/common/env"
	"pkg/common/logger"
	"pkg/common/response"
	"pkg/proto"

	"google.golang.org/grpc"
)

var receiptServer *ReceiptServer = &ReceiptServer{
	RECEIPTS: make(map[string]*ReceiptData),
}

func newReceipt(w http.ResponseWriter, r *http.Request) {
	orderId := r.PathValue("orderId")
	if len(orderId) == 0 {
		response.Fail(w, "orderId is required")
		return
	}
	logger.Info("receipt created for order #%s", orderId)

	resp := receiptServer.GenerateReceipt(
		context.Background(),
		&proto.GenerateReceiptRequest{OrderId: orderId},
	)

	if !resp.Ok {
		response.Fail(w, resp.Message)
		return
	}
	response.Ok(w, resp.Message)
}

func getReceipts(w http.ResponseWriter, r *http.Request) {
	logger.Info("listing all the receipts")

	data := map[string]any{
		"receipts": receiptServer.ListReceipts(),
	}
	resp, err := json.Marshal(data)
	if err != nil {
		logger.Error("cannot stringify data")
		return
	}
	response.Ok(w, resp)
}

func handlers() {
	http.HandleFunc("POST /receipts/new/{orderId}", newReceipt)
	http.HandleFunc("GET /receipts", getReceipts)
}

func runServer() {
	port := env.Get("PORT", "4211")
	url := "http://localhost:" + port

	listener, err := net.Listen("tcp", ":"+port)

	if err != nil {
		logger.Fatal("could not stat tcp serever\n%v", err)
		return
	}

	grpcServer := grpc.NewServer()

	proto.RegisterReceiptServiceServer(
		grpcServer,
		receiptServer.UnimplementedReceiptServiceServer,
	)

	logger.Warn("receipts db server is running at %s", url)

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func main() {
	runServer()
}
