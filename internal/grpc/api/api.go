package api

import (
	"context"
	"net"

	pb "github.com/MaksimMakarenko1001/ya-go-advanced-gophkeeper/api/proto"
	subnetService "github.com/MaksimMakarenko1001/ya-go-advanced-gophkeeper/internal/service/subnetService/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type API struct {
	pb.UnimplementedGophkeeperServer

	subnetService   subnetService.SubnetService
	registerService any
	loginService    any
}

func New(
	subnetService subnetService.SubnetService,
	registerService any,
	loginService any,
) *API {
	return &API{
		subnetService:   subnetService,
		registerService: registerService,
		loginService:    loginService,
	}
}

func (api *API) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	return api.registerService.Call(ctx, req)
}

func (api *API) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	return api.loginService.Call(ctx, req)
}

func (api *API) WithTrustedSubnet() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		var realIP string
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			values := md.Get("x-real-ip")
			if len(values) > 0 {
				realIP = values[0]
			}
		}

		if err := api.subnetService.Validate(ctx, net.ParseIP(realIP)); err != nil {
			return nil, status.Error(codes.PermissionDenied, "missing x-real-ip")
		}

		return handler(ctx, req)
	}
}
