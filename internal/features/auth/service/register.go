package service

import "context"

func (s *UserService) Register(
	ctx context.Context,
	name string,
	email string,
	password string,
) (string, error)