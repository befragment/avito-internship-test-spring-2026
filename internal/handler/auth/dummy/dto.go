package dummy

type DummyLoginRequest struct {
	Role string `json:"role" example:"admin" enums:"admin,user"`
}

type DummyLoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

func toTokenResponse(token string) DummyLoginResponse {
	return DummyLoginResponse{Token: token}
}
