package grpcdispatch

import (
	"context"

	"google.golang.org/grpc"
)

type DispatchRequest struct {
	DeliveryID string `json:"delivery_id"`
}

type DispatchResponse struct {
	DeliveryID string  `json:"delivery_id"`
	CourierID  string  `json:"courier_id"`
	Score      float64 `json:"score"`
	Note       string  `json:"note"`
}

type DispatchServiceServer interface {
	AssignDelivery(context.Context, *DispatchRequest) (*DispatchResponse, error)
}

func RegisterDispatchServiceServer(server grpc.ServiceRegistrar, implementation DispatchServiceServer) {
	server.RegisterService(&DispatchServiceDesc, implementation)
}

func assignDeliveryHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(DispatchRequest)
	if err := dec(request); err != nil {
		return nil, err
	}

	if interceptor == nil {
		return srv.(DispatchServiceServer).AssignDelivery(ctx, request)
	}

	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/origin.dispatch.v1.DispatchService/AssignDelivery",
	}

	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(DispatchServiceServer).AssignDelivery(ctx, req.(*DispatchRequest))
	}

	return interceptor(ctx, request, info, handler)
}

var DispatchServiceDesc = grpc.ServiceDesc{
	ServiceName: "origin.dispatch.v1.DispatchService",
	HandlerType: (*DispatchServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "AssignDelivery",
			Handler:    assignDeliveryHandler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "origin.dispatch.v1",
}
