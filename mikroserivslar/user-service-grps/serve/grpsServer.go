package serve

import (
	"log"
	"net"

	"userservice/handler"
	"userservice/userservice/pb"

	"google.golang.org/grpc"
)

func StartGRPCServer(userHandler *handler.UserHandler, port string) {
    lis, err := net.Listen("tcp", port)
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    grpcServer := grpc.NewServer()
    pb.RegisterUserServiceServer(grpcServer, userHandler)

    log.Printf("gRPC server is running on %s", port)
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
