package main

import (
    "context"
    "log"
    "time"
    
      "client/userservice/pb"


    "google.golang.org/grpc"
)




func main() {
    // Serverga ulanadi
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("did not connect: %v", err)
    }
    defer conn.Close()

    client := pb.NewUserServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    // User yaratish
    user, err := client.CreateUser(ctx, &pb.CreateUserRequest{
        Name:  "Ali",
        Email: "ali@example.com",
    })
    if err != nil {
        log.Fatalf("could not create user: %v", err)
    }
    log.Printf("Created user: %v", user)

    // User olish
    got, err := client.GetUser(ctx, &pb.GetUserRequest{Id: user.Id})
    if err != nil {
        log.Fatalf("could not get user: %v", err)
    }
    log.Printf("Got user: %v", got)
}
