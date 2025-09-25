package handler

import (
	"context"
	"userservice/storage"

)
import pb "userservice/userservice/pb"

type UserHandler struct {
    pb.UnimplementedUserServiceServer
    storage *storage.MemoryStorage
}

func NewUserHandler(storage *storage.MemoryStorage) *UserHandler {
    return &UserHandler{storage: storage}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
    return h.storage.CreateUser(req.Name, req.Email), nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    user, ok := h.storage.GetUser(req.Id)
    if !ok {
        return nil, nil
    }
    return user, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
    user, ok := h.storage.UpdateUser(req.Id, req.Name, req.Email)
    if !ok {
        return nil, nil
    }
    return user, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.User, error) {
    user, ok := h.storage.DeleteUser(req.Id)
    if !ok {
        return nil, nil
    }
    return user, nil
}

func (h *UserHandler) GetAllUsers(ctx context.Context, req *pb.GetAllUsersRequest) (*pb.GetAllUsersResponse, error) {
    users := h.storage.GetAllUsers()
    return &pb.GetAllUsersResponse{Users: users}, nil
}
