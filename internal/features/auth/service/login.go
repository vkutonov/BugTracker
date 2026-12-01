package service

import "context"

func (s *UserService) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error)
