package clients

import (
	"field-service/clients/config"
	client "field-service/clients/user"
	config2 "field-service/config"
)

type ClientRegistry struct{}

type IClientRegistry interface {
	GetUser() client.IUserClient
}

func NewClientRegistry() IClientRegistry {
	return &ClientRegistry{}
}

func (c *ClientRegistry) GetUser() client.IUserClient {
	return client.NewUserClient(
		config.NewClientConfig(
			config.WithBaseURL(config2.Config.InternalService.User.Host),
			config.WithSignatureKey(config2.Config.SignatureKey),
		),
	)
}
