package user

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/rishabhdevwork/go-web-chat/utils"
)

type service struct {
	repo    Repository
	timeOut time.Duration
}

func NewService(repo Repository) Service {
	return &service{
		repo:    repo,
		timeOut: time.Duration(2) * time.Second,
	}
}

func (s *service) CreateUser(c context.Context, req *CreateUserReq) (*CreateUserResp, error) {
	ctx, cancel := context.WithTimeout(c, s.timeOut)
	defer cancel()

	hashedPassword, err := utils.HashedPassword(req.Password)
	if err != nil {
		return &CreateUserResp{}, err
	}

	u := &User{
		UserName: req.UserName,
		Password: string(hashedPassword),
		EmailId:  req.EmailId,
	}

	r, err := s.repo.CreateUser(ctx, u)
	if err != nil {
		return &CreateUserResp{}, err
	}

	res := &CreateUserResp{
		Id:       strconv.Itoa(int(r.Id)),
		UserName: r.UserName,
		EmailId:  r.EmailId,
	}

	return res, nil

}

func (s *service) Login(c context.Context, req *LoginReq) (*LoginResp, error) {
	ctx, cancel := context.WithTimeout(c, s.timeOut)
	defer cancel()

	user, err := s.repo.GetUserByEmail(ctx, req.EmailId)
	if err != nil {
		fmt.Printf("here++++ %v", err)
		return &LoginResp{}, err
	}

	token, err := utils.GenerateToken(strconv.Itoa(int(user.Id)), user.UserName)
	if err != nil {
		fmt.Printf("here1111 %v", err)
		return &LoginResp{}, err
	}

	resp := &LoginResp{
		UserName: user.UserName,
		Id:       strconv.Itoa(int(user.Id)),
		Token:    token,
	}

	return resp, nil
}
