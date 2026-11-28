package web

type CreateGameRequest struct {
	VsComputer bool `json:"vs_computer"`
}

type InputBoard struct {
	Board []int `json:"board" binding:"required,len=9"`
}
