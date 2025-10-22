package user

import "context"

type User struct {
	Id       int64  `json:"id"`
	UserName string `json:"username"`
	EmailId  string `json:"email"`
	Password string `json:"password"`
}

type CreateUserReq struct {
	UserName string `json:"username"`
	EmailId  string `json:"email"`
	Password string `json:"password"`
}

type CreateUserResp struct {
	Id       string `json:"id"`
	UserName string `json:"username"`
	EmailId  string `json:"email"`
}

type LoginReq struct {
	EmailId  string `json:"email"`
	Password string `json:"password"`
}

type LoginResp struct {
	Id       string `json:"id"`
	UserName string `json:"username"`
	Token    string `json:"token"`
}

type Repository interface {
	CreateUser(ctx context.Context, user *User) (*User, error)
	GetUserByEmail(ctx context.Context, emailId string) (*User, error)
}

type Service interface {
	CreateUser(c context.Context, req *CreateUserReq) (*CreateUserResp, error)
	Login(c context.Context, req *LoginReq) (*LoginResp, error)
}
