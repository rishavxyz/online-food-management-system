package main

import (
	"context"
	"errors"
	"fmt"
	"pkg/common/logger"
	"pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderData struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	CreatedAt string `json:"createdAt"`
}

var Orders = make(map[string]*OrderData)

func NewOrder(data *OrderData) (string, error) {
	if Orders[data.Id] != nil {
		return "", fmt.Errorf("duplicate order of #%s", data.Id)
	}
	Orders[data.Id] = data

	conn, err := grpc.NewClient("localhost:4211", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("%s", err.Error())
	}
	defer conn.Close()

	client := proto.NewReceiptServiceClient(conn)
	resp, _ := client.GenerateReceipt(
		context.Background(),
		&proto.GenerateReceiptRequest{
			OrderId: data.Id,
		},
	)

	if err != nil {
		return "", errors.New(resp.Message)
	}

	return resp.Message, nil
}

func DeleteOrder(id string) error {
	if Orders[id] == nil {
		return fmt.Errorf("oder #%s does not exist", id)
	}
	delete(Orders, id)
	return nil
}

func ListOrders() []OrderData {
	orders := make([]OrderData, 0)
	for _, order := range Orders {
		orders = append(orders, *order)
	}
	return orders
}
