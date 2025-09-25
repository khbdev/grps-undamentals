package storage

import (
	"userservice/userservice/pb"
)

type MemoryStorage struct {
    users  map[int32]*pb.User
    nextID int32
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        users:  make(map[int32]*pb.User),
        nextID: 1,
    }
}

func (m *MemoryStorage) CreateUser(name, email string) *pb.User {
    user := &pb.User{Id: m.nextID, Name: name, Email: email}
    m.users[m.nextID] = user
    m.nextID++
    return user
}

func (m *MemoryStorage) GetUser(id int32) (*pb.User, bool) {
    u, ok := m.users[id]
    return u, ok
}

func (m *MemoryStorage) UpdateUser(id int32, name, email string) (*pb.User, bool) {
    user, ok := m.users[id]
    if !ok {
        return nil, false
    }
    user.Name = name
    user.Email = email
    return user, true
}

func (m *MemoryStorage) DeleteUser(id int32) (*pb.User, bool) {
    user, ok := m.users[id]
    if !ok {
        return nil, false
    }
    delete(m.users, id)
    return user, true
}

func (m *MemoryStorage) GetAllUsers() []*pb.User {
    var list []*pb.User
    for _, u := range m.users {
        list = append(list, u)
    }
    return list
}
