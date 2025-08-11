package main

import (
	"context"
	"pkg/proto"

	"github.com/google/uuid"
)

type ReceiptData struct {
	Id      string `json:"id"`
	OrderId string `json:"orderId"`
}

type ReceiptServer struct {
	proto.UnimplementedReceiptServiceServer
	RECEIPTS map[string]*ReceiptData
}

func (s *ReceiptServer) GenerateReceipt(
	ctx context.Context,
	req *proto.GenerateReceiptRequest,
) *proto.GenerateReceiptResponse {

	orderId := req.OrderId

	if s.RECEIPTS[orderId] != nil {
		return &proto.GenerateReceiptResponse{
			Ok:      false,
			Message: "Receipt already exists for order #" + orderId,
		}
	}

	s.RECEIPTS[orderId] = &ReceiptData{uuid.NewString(), orderId}
	return &proto.GenerateReceiptResponse{
		Ok:      true,
		Message: "receipt has been generated for order #" + orderId,
	}
}

func (s *ReceiptServer) ListReceipts() []ReceiptData {
	receipts := make([]ReceiptData, 0)
	for _, order := range s.RECEIPTS {
		receipts = append(receipts, *order)
	}
	return receipts
}
