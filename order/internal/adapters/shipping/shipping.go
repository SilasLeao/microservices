package shipping_adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/SilasLeao/microservices-proto/golang/shipping"
	"github.com/SilasLeao/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Adapter struct {
	client shipping.ShippingClient
}

func NewAdapter(url string) (*Adapter, error) {
	conn, err := grpc.Dial(
		url,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Adapter{
		client: shipping.NewShippingClient(conn),
	}, nil
}

func (a *Adapter) CreateShipping(order *domain.Order) error {
	var items []*shipping.ShippingItem

	for _, item := range order.OrderItems {
		items = append(items, &shipping.ShippingItem{
			ProductCode: item.ProductCode,
			Quantity:    int32(item.Quantity),
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := a.client.Create(ctx, &shipping.CreateShippingRequest{
		OrderId: order.ID,
		Items:   items,
	})

	if err != nil {
		return err
	}

	fmt.Printf("Prazo de %d dia(s) para o pedido %d\n",
		resp.DeliveryDays, order.ID)

	return nil
}
