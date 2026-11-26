package dto

type CredentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ConfirmRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type EmailRequest struct {
	Email string `json:"email"`
}

type RegisterResponse struct {
	Message              string `json:"message"`
	ConfirmationRequired bool   `json:"confirmation_required"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type ResendConfirmationResponse struct {
	Message        string `json:"message"`
	DeliveryMedium string `json:"delivery_medium,omitempty"`
	Destination    string `json:"destination,omitempty"`
}

type TokensResponse struct {
	AccessToken  string `json:"access_token"`
	IDToken      string `json:"id_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int32  `json:"expires_in"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
