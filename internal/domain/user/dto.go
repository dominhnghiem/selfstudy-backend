package user

type CreateReq struct {
	Name  string `json:"name"  validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email,max=100"`
}

type UpdateReq struct {
	Name  string `json:"name"  validate:"omitempty,min=2,max=100"`
	Email string `json:"email" validate:"omitempty,email,max=100"`
}

// (tuỳ chọn) Chuẩn hoá response
type UserRes struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func toRes(u *User) UserRes { return UserRes{ID: u.ID, Name: u.Name, Email: u.Email} }
