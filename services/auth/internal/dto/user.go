package dto

type CreateUserDTO struct {
	Email       string
	PhoneNumber string
	Password    string
	AccountType string
}

type LoginRequestDTO struct {
	Email    string
	Password string
}

type AuthResponseDTO struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
